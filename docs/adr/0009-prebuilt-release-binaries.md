# 0009. Prebuilt release binaries, downloaded by the Action

Date: 2026-12-10. Status: accepted.

## Context

The Action used to install Go with `setup-go` and compile `crawl-ready` from the Action's own checkout on every run. The audit itself takes well under a second; installing the toolchain and building took most of the step's time, and it made every workflow that used the Action depend on the Go version in `go.mod` being downloadable. People without Go had only `go install` or Docker.

## Decision

- `scripts/build-release.sh` cross-compiles a static binary (`CGO_ENABLED=0`, `-trimpath`, `-s -w`) for `linux`, `darwin` and `windows` on `amd64` and `arm64`, and packs each with `LICENSE` and `README.md`: `crawl-ready_<version>_<os>_<arch>.tar.gz`, or `.zip` for Windows. It writes `checksums.txt` with the SHA-256 of every archive.
- semantic-release runs the script after it has written the new version to `internal/version/VERSION`, so each binary reports the version of the release it is attached to, and its GitHub plugin uploads the six archives and `checksums.txt`. A step after the release fails the workflow if any of the seven files is missing.
- The Action runs `scripts/action-install.sh`: it maps `runner.os` and `runner.arch` to an archive, downloads it and `checksums.txt` from the release named in the `internal/version/VERSION` file at the Action's ref, refuses an archive whose checksum does not match or is not listed, and unpacks only the binary. There is no fallback to building from source: a silent fallback would hide a broken release behind a slow run.
- semantic-release pushes the release commit and tag before it creates the GitHub Release, so a run that stops in between leaves a tagged version with no release, which later runs skip. The release job first runs `scripts/recover-release.sh`: when the newest version tag before `HEAD` has no GitHub Release, it builds that tag's archives and publishes them with the tag's changelog section, then moves `v0`.
- `scripts/move-v0.sh` moves `v0`. GitHub refuses to let the workflow token update a ref when that changes files under `.github/workflows`, but lets it create one at a commit already on `main`; so a refused update is retried as delete and create, and a refused create restores `v0` where it was. Moving `v0` never fails a published release: at worst `v0` stays on the previous release, which still works, until the next release moves it.
- `version` picks another release and `release-url` another host with the same layout (`<url>/v<version>/<archive>`). CI uses `release-url` with a `file://` URL to run the Action, without `setup-go`, on the archives the pull request itself builds.

## Consequences

- The Action runs only from a ref that has a release: a release tag, or `v0`, which semantic-release moves after uploading. A branch or a commit between releases names a version whose archives do not exist yet, or are older than the code, and the download fails or runs the older binary.
- The checksum guards against a corrupted or truncated download, not against a compromised release, because both files come from the same place. Signing the checksums would close that and is left for later.
- Each release adds about 25 MB of archives and a minute and a half of cross-compiling to the release job.
