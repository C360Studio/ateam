# harness

## MODIFIED Requirements

### Requirement: Forge token roles

`ateam` SHALL authenticate forge reads (board sync, pickup, review evidence) with `ATEAM_TOKEN_READ` and forge writes (PR comments, label bootstrap) with `ATEAM_TOKEN_WRITE`, each falling back to the other when only one is set, and SHALL keep the existing Gitea (`GITEA_TOKEN`, then `ATEAM_GITEA_TOKEN`) and GitHub (`GH_TOKEN`, `GITHUB_TOKEN`, then `gh auth`) resolution when neither is set. Values are trimmed; a whitespace-only value counts as unset.

#### Scenario: Separate read and write tokens

- **WHEN** `ATEAM_TOKEN_READ` and `ATEAM_TOKEN_WRITE` hold different tokens
- **THEN** Gitea board sync sends the read token and a Gitea PR handoff comment or label bootstrap sends the write token, `gh` list calls run with the read token as `GH_TOKEN` and `gh pr comment` / `gh label create` with the write token, and review evidence uses the read token

#### Scenario: One role token serves both roles

- **WHEN** only one of `ATEAM_TOKEN_READ` and `ATEAM_TOKEN_WRITE` is set
- **THEN** that token authenticates both reads and writes, ahead of `GITEA_TOKEN` or `GH_TOKEN`

#### Scenario: Doctor warns on a shared token

- **WHEN** `ateam doctor` runs and reads and writes resolve to the same token (neither role variable set, only one set, or both set to one value)
- **THEN** it warns `forge reads and writes share one token; set ATEAM_TOKEN_READ and ATEAM_TOKEN_WRITE to separate tokens scoped to each role`, prints no token value, and `--check` still passes on that warning alone

#### Scenario: An explicit forge decides

- **WHEN** `ATEAM_FORGE` is `github` or `gitea`, in any letter case, no forge list is committed or saved, and no command flag names the other forge
- **THEN** no token is sent to the other forge, whatever origin's host is called and whether or not `GITEA_URL` is set, a forge remembered from an earlier sync included
- **AND** with GitHub chosen and an origin whose host name contains `gitea`, no GitHub repository is inferred from origin: a command that needs one stops, and the merge check leaves the repository to `gh`
- **AND** with `ATEAM_FORGE` unset, and outside Actions for the merge check, `GITEA_URL`, then a host name containing `gitea`, then one containing `github.com`, then any other host as Gitea decides

#### Scenario: A forge list wins over the explicit forge

- **WHEN** a forge list is committed or saved and `ATEAM_FORGE` names a forge that is not in it
- **THEN** sync, pickup and handoff use the listed forge, while the merge check, which reads no list, follows `ATEAM_FORGE`

#### Scenario: No Gitea token goes to github.com

- **WHEN** Gitea is selected by `ATEAM_FORGE`, `GITEA_URL`, a command's flag, an Actions job or a forge list, and the host the HTTP transport would dial, after its internationalized-name conversion and without letter case, final dot or port, is github.com or a name under it
- **THEN** no request is sent to that address or, in its place, to origin, and the command reports an error that names `GITEA_URL` and no host
- **AND** an address whose host name cannot be converted is refused the same way, and an internationalized Gitea address is read as before
