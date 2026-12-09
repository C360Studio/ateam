import { test as base } from '@playwright/test';
import { spawn, execFileSync, type ChildProcess } from 'node:child_process';
import { cpSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const binary = process.env.ATEAM_E2E_BINARY || path.resolve(here, '../../bin/ateam');
const startTimeoutMs = 10_000;
const stopTimeoutMs = 5_000;

// A server environment with nothing inherited but PATH: a developer's GITEA_URL, GH_TOKEN or ATEAM_* would
// otherwise point the test server at a live forge or change its auth (#352 E1). HOME is the temp directory so
// git reads no user config. The board's usage panel makes every journey call /api/usage (#744 D6), so the fake agy
// comes first on PATH and Codex reads a recorded log: no journey runs the real agy or reads real Codex history.
// Per-run tokens (#745) read Claude Code transcripts from CLAUDE_CONFIG_DIR, a throwaway folder holding one recorded
// session made in the test repository, so no journey reads the real ~/.claude.
const usageFixture = path.join(here, 'usage');
function serverEnv(home: string, claudeDir: string): NodeJS.ProcessEnv {
	return {
		PATH: [path.join(usageFixture, 'fake-bin'), process.env.PATH ?? ''].join(path.delimiter),
		CODEX_HOME: path.join(usageFixture, 'codex'),
		CLAUDE_CONFIG_DIR: claudeDir,
		HOME: home,
		GIT_CONFIG_NOSYSTEM: '1',
		GIT_AUTHOR_NAME: 'e2e',
		GIT_AUTHOR_EMAIL: 'e2e@example.invalid',
		GIT_COMMITTER_NAME: 'e2e',
		GIT_COMMITTER_EMAIL: 'e2e@example.invalid'
	};
}

// startServer runs bin/ateam serve on a kernel-chosen loopback port and resolves with its URL once the server
// announces it; on timeout or early exit it kills the process and rejects with everything the server printed.
function startServer(cwd: string, env: NodeJS.ProcessEnv): Promise<{ url: string; proc: ChildProcess }> {
	return new Promise((resolve, reject) => {
		const proc = spawn(binary, ['serve', '--addr', '127.0.0.1:0'], { cwd, env, stdio: ['ignore', 'pipe', 'pipe'] });
		let output = '';
		const fail = (why: string) => {
			clearTimeout(timer);
			proc.kill('SIGKILL');
			reject(new Error(`ateam serve (${binary}) ${why}; output:\n${output}`));
		};
		const timer = setTimeout(() => fail(`did not announce a listen address within ${startTimeoutMs} ms`), startTimeoutMs);
		proc.on('error', (err) => fail(`failed to start: ${err.message}`));
		proc.on('exit', (code, signal) => fail(`exited before listening (code ${code}, signal ${signal})`));
		proc.stderr!.on('data', (d) => (output += d));
		proc.stdout!.on('data', (d) => {
			output += d;
			const m = /listening on (http:\/\/127\.0\.0\.1:\d+)/.exec(output);
			if (m) {
				clearTimeout(timer);
				proc.removeAllListeners('exit');
				resolve({ url: m[1], proc });
			}
		});
	});
}

async function stopServer(proc: ChildProcess): Promise<void> {
	if (proc.exitCode !== null || proc.signalCode !== null) return;
	const exited = new Promise<void>((resolve) => proc.once('exit', () => resolve()));
	proc.kill('SIGTERM');
	const timer = setTimeout(() => proc.kill('SIGKILL'), stopTimeoutMs);
	await exited;
	clearTimeout(timer);
}

// writeTranscript puts e2e/tokens/claude-session.jsonl where Claude Code keeps a session started in repo, with its
// folders rewritten to repo as git reports it (the real path, as macOS temp folders are symlinked).
function writeTranscript(claudeDir: string, repo: string) {
	const real = realpathSync(repo);
	const project = path.join(claudeDir, 'projects', real.replace(/[^A-Za-z0-9]/g, '-'));
	mkdirSync(project, { recursive: true });
	const body = readFileSync(path.join(here, 'tokens', 'claude-session.jsonl'), 'utf8').replaceAll('__REPO__', real);
	writeFileSync(path.join(project, 'e2e-session.jsonl'), body);
}

// test is Playwright's test with baseURL pointed at a server of its own over a throwaway copy of e2e/repo, a
// git repository with no remote, so no test touches a user repository, a forge or another test's cards.
export const test = base.extend({
	baseURL: async ({}, use, testInfo) => {
		const dir = mkdtempSync(path.join(tmpdir(), 'ateam-e2e-'));
		const claudeDir = mkdtempSync(path.join(tmpdir(), 'ateam-e2e-claude-'));
		try {
			cpSync(path.join(here, 'repo'), dir, { recursive: true });
			writeTranscript(claudeDir, dir);
			const env = serverEnv(dir, claudeDir);
			execFileSync('git', ['init', '-q', '-b', 'main'], { cwd: dir, env });
			execFileSync('git', ['add', '.'], { cwd: dir, env });
			execFileSync('git', ['commit', '-q', '-m', 'fixture'], { cwd: dir, env });
			const { url, proc } = await startServer(dir, env);
			let log = '';
			proc.stdout!.on('data', (d) => (log += d));
			proc.stderr!.on('data', (d) => (log += d));
			try {
				await use(url);
			} finally {
				await stopServer(proc);
				if (log) await testInfo.attach('ateam-serve.log', { body: log, contentType: 'text/plain' });
			}
		} finally {
			rmSync(dir, { recursive: true, force: true });
			rmSync(claudeDir, { recursive: true, force: true });
		}
	}
});

export { expect } from '@playwright/test';
