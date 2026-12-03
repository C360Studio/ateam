#!/usr/bin/env bash
# Gate files check (#140). Runs from .github/workflows/gate-files.yml (or
# .gitea/workflows/gate-files.yml) on pull_request (#360), so the forge takes
# this script and that workflow from the pull request's tree: a pull request
# that edits either is judged by its edited copy, and review is the control.
#
# A pull request whose changed files (or a rename's previous path) include a
# gate file fails until it carries the owner-only label below and its newest
# comment starting "gate-change-approved: <sha>" names the live head, so an
# approval covers one revision and a later push fails until the owner approves
# again (#319). With a shared forge login both are an attestation, not proof of
# who wrote them.
#
# Usage: gate-files.sh <pr-number> [<head-sha>]
# With a head (the workflows pass the event's pull_request.head.sha; a hand run
# passes the commit it pushed), the check judges the pull request only once the
# forge reports that head (#593): right after a push the forge can still show
# the previous head and its file list, and a check started for the new head
# must not pass on them. It reads the pull request again on the retry waits
# while the head differs, then exits 2. Every verdict line names the head.
# A read that fails exits 2 naming the read; it never counts as "no gate files".
# Each read gets four attempts first (#441), so one transient forge error does
# not decide the check.
# Needs gh and jq on GitHub. With ATEAM_FORGE=gitea it needs curl and jq and
# reads Gitea's API v1 at GITHUB_SERVER_URL for GITHUB_REPOSITORY (Gitea
# Actions sets both) with GITEA_TOKEN (#143).
set -uo pipefail

readonly approval=gate-change-approved
readonly gate='^(\.agents/review-policy\.json|scripts/merge-check\.sh|scripts/gate-files\.sh|\.github/workflows/|\.gitea/workflows/|internal/review/|\.agents/hosts/|Taskfile\.yml$|cmd/ateam/review\.go$)'

pr=${1:-}
want=${2:-}
case "$pr" in
  '' | *[!0-9]*) echo "gate-files: usage: gate-files.sh <pr-number> [<head-sha>]" >&2; exit 2 ;;
esac
if [ -n "$want" ] && ! printf '%s' "$want" | grep -qxE '[0-9a-f]{40}'; then
  echo "gate-files: usage: the head '$want' is not a full lowercase 40-hex commit sha" >&2
  exit 2
fi

# retry runs one read up to four times, waiting 5, 15, then 40 seconds between
# attempts: on 2026-11-27 GitHub answered the files read with HTTP 500 under
# load and every PR's check went red on the first try (#441). No read here has
# a failure that means an answer, so every failure is tried again, and the last
# one still fails the read. Each attempt's output is kept apart, so pages a
# failed --paginate attempt printed never reach the next. ATEAM_GATE_RETRY_WAITS
# replaces the waits for tests; the workflows never set it.
retry() {
  local wait out
  for wait in ${ATEAM_GATE_RETRY_WAITS-5 15 40} ''; do
    if out=$("$@"); then
      printf '%s\n' "$out"
      return 0
    fi
    [ -z "$wait" ] && break
    echo "gate-files: a read of pull request #$pr failed; trying again in ${wait}s" >&2
    sleep "$wait"
  done
  return 1
}

if [ "${ATEAM_FORGE:-}" = gitea ]; then
  api=${GITHUB_SERVER_URL:-}
  api="${api%/}/api/v1/repos/${GITHUB_REPOSITORY:-}"
  # The token goes to curl on stdin (-H @-), never in its argv, which other
  # users of a shared runner can read; printf is a builtin, so neither is it.
  get_once() { printf 'Authorization: token %s\n' "${GITEA_TOKEN:-}" | curl -fsS --max-time 30 -H @- -H 'Accept: application/json' "$api/$1"; }
  get() { retry get_once "$1"; }
  read_pull() { get "pulls/$pr"; }
  # Every page until an empty one; 200 pages of 50 is past GitHub's 3,000-file
  # ceiling, and reaching it is a failed read, never a short list.
  read_files() {
    local page=1 body
    while [ "$page" -le 200 ]; do
      body=$(get "pulls/$pr/files?page=$page&limit=50") || return 1
      [ "$(printf '%s' "$body" | jq 'length' 2>/dev/null)" = 0 ] && return 0
      printf '%s\n' "$body"
      page=$((page + 1))
    done
    return 1
  }
  read_labels() { printf '%s' "$pull" | jq -r '(.labels // [])[].name'; }
  # Gitea's issue comments endpoint returns the whole thread, oldest first.
  read_comments() { get "issues/$pr/comments"; }
else
  read_pull() { retry gh api "repos/{owner}/{repo}/pulls/$pr"; }
  read_files() { retry gh api --paginate "repos/{owner}/{repo}/pulls/$pr/files?per_page=100"; }
  read_labels() { retry gh pr view "$pr" --json labels --jq '.labels[].name'; }
  read_comments() { retry gh api --paginate "repos/{owner}/{repo}/issues/$pr/comments?per_page=100"; }
fi

read_head() {
  if ! pull=$(read_pull); then
    echo "gate-files: unavailable: could not read pull request #$pr" >&2
    exit 2
  fi
  if ! head=$(printf '%s' "$pull" | jq -er '.head.sha | select(type == "string" and test("^[0-9a-f]{40}$"))'); then
    echo "gate-files: unavailable: pull request #$pr has no head sha" >&2
    exit 2
  fi
}
read_head
if [ -n "$want" ]; then
  for wait in ${ATEAM_GATE_RETRY_WAITS-5 15 40} ''; do
    [ "$head" = "$want" ] && break
    if [ -z "$wait" ]; then
      echo "gate-files: unavailable: pull request #$pr is at head $head, not $want, the head this check was started for" >&2
      exit 2
    fi
    echo "gate-files: pull request #$pr is at head $head, not $want; reading it again in ${wait}s" >&2
    sleep "$wait"
    read_head
  done
fi
if ! pages=$(read_files); then
  echo "gate-files: unavailable: could not read the changed files of pull request #$pr" >&2
  exit 2
fi
# Every page must be a list of file objects. The listing stops at 3,000 files,
# so a list shorter than the PR's changed_files is incomplete: a gate file past
# the cut would read as "no gate file". Both cases exit 2, never 0.
if ! list=$(printf '%s' "$pages" | jq -c -s 'if all(.[]; type == "array" and all(.[]; type == "object" and (.filename | type) == "string" and (.previous_filename == null or (.previous_filename | type) == "string"))) then add // [] else error("not pages of files") end'); then
  echo "gate-files: unavailable: the changed files of pull request #$pr are not a list of files" >&2
  exit 2
fi
if ! printf '%s' "$pull" | jq -e --argjson n "$(printf '%s' "$list" | jq length)" '(.changed_files | type) == "number" and .changed_files == $n' >/dev/null; then
  echo "gate-files: unavailable: the file list of pull request #$pr is incomplete or its changed_files is missing" >&2
  exit 2
fi
files=$(printf '%s' "$list" | jq -r '.[] | .filename, (.previous_filename // empty)')
touched=$(printf '%s\n' "$files" | grep -E "$gate" | sort -u)
if [ -z "$touched" ]; then
  echo "gate-files: ok: pull request #$pr touches no gate file at $head"
  exit 0
fi
if ! labels=$(read_labels); then
  echo "gate-files: unavailable: could not read the labels of pull request #$pr" >&2
  exit 2
fi
echo "gate-files: pull request #$pr touches gate files at $head:"
printf '%s\n' "$touched" | sed 's/^/  /'
if ! printf '%s\n' "$labels" | grep -qx "$approval"; then
  echo "gate-files: FAIL: a gate-file change waits for the owner to add the label $approval" >&2
  exit 1
fi
if ! comments=$(read_comments); then
  echo "gate-files: unavailable: could not read the comments of pull request #$pr" >&2
  exit 2
fi
# The newest approval comment wins, so a later one for an older sha revokes.
if ! approved=$(printf '%s' "$comments" | jq -r -s --arg a "$approval" 'if all(.[]; type == "array" and all(.[]; type == "object")) then [.[][] | (.body // "") | sub("^\\s+"; "") | capture("^" + $a + ": (?<sha>[0-9a-fA-F]{7,40})(?![0-9a-zA-Z])")? | .sha | ascii_downcase] | last // "" else error("not pages of comments") end'); then
  echo "gate-files: unavailable: the comments of pull request #$pr are not a list of comments" >&2
  exit 2
fi
again="the owner posts '$approval: $head' and re-applies the label $approval"
if [ -z "$approved" ]; then
  echo "gate-files: FAIL: labelled $approval, but no '$approval: <sha>' comment names a commit; $again" >&2
  exit 1
fi
case "$head" in
  "$approved"*) ;;
  *)
    echo "gate-files: FAIL: the owner's approval covers $approved, not head $head; $again" >&2
    exit 1
    ;;
esac
echo "gate-files: ok: labelled $approval by the owner and approved at $head"
exit 0
