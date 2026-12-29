# Dashboard releases

For `Yangshengyi035717/frp`, publish once per completed and verified change batch,
not on individual saves. This procedure applies only to this fork. Stop on
unrelated changes, failed checks, conflicting remote history or a user request
to keep changes local. Never push to the upstream `origin`.

1. Check `git status --short --branch` and `git remote get-url --push --all github`.
   The only push URL must be `git@github.com:Yangshengyi035717/frp.git`.
   Fetch `github main`, check that `github/main` is an ancestor of HEAD and review
   the entire outgoing diff. Check both local and remote tags before choosing
   the next unused `vX.Y.Z-ui.N`. Never move an existing tag or force a push.
2. Set `var version = "X.Y.Z-ui.N"` in `pkg/util/version/version.go` and match
   the package version in `desktop/Cargo.toml` and `desktop/Cargo.lock`. Prepend
   `## vX.Y.Z-ui.N · Title` and the release notes to `Release.md`. Use `###` for
   subsections. Run the relevant tests, vet, dashboard checks and builds.
   On Windows x64 with stable Rust (MSVC), run
   `cargo test --release --locked --manifest-path desktop/Cargo.toml` and
   `cargo build --release --locked --manifest-path desktop/Cargo.toml`.
   Run the local frps integration check in [desktop/README.md](../../desktop/README.md)
   for protocol changes; the standard CI suite does not run ignored tests.
3. Stage only the reviewed sources, tests and docs for this batch. Never include
   `bin/`, `release/`, `.cache/`, live configs, stores, logs or credentials.
   Review `git diff --cached` and `git diff --cached --check`, then commit.
4. Create an annotated tag on that commit and push both refs atomically.
   These PowerShell commands assume the reviewed commit is HEAD:

   ```powershell
   $tag = (Get-Content -LiteralPath "Release.md" -TotalCount 1).Split(" ")[1]
   if ($tag -cnotmatch '^v[0-9]+\.[0-9]+\.[0-9]+-ui\.[0-9]+$') { throw "Unexpected version" }
   git tag -a "$tag" -m "frp $tag" HEAD
   if ($LASTEXITCODE) { throw "Tag creation failed" }
   git push --atomic github "HEAD:refs/heads/main" "refs/tags/$tag"
   if ($LASTEXITCODE) { throw "Check both remote refs before retrying" }
   ```

5. Follow [Dashboard release](https://github.com/Yangshengyi035717/frp/actions/workflows/dashboard-release.yml).
   A new UI tag triggers the Go/web and Windows desktop builds in parallel.
   The publish job waits for both, compares all four package checksums, checks
   both refs, uploads to a draft and verifies all five SHA-256 digests.
   Confirm that the tag resolves to the same commit as `main` and that
   [Latest](https://github.com/Yangshengyi035717/frp/releases/latest) contains
   `SHA256SUMS.txt` and these four packages in checksum-file order:

   - `frp_X.Y.Z-ui.N_windows_amd64.zip` (frpc and frps)
   - `frps_X.Y.Z-ui.N_linux_amd64.tar.gz`
   - `frpc_X.Y.Z-ui.N_linux_amd64.tar.gz`
   - `frpc-desktop_X.Y.Z-ui.N_windows_amd64.zip`

   Each Linux tarball must contain only its dashboard-enabled binary and
   `LICENSE` under a directory named after the archive without `.tar.gz`.
   Check that both Linux binaries print `X.Y.Z-ui.N` with `--version`. The desktop
   ZIP must contain only `frpc-desktop.exe`, `LICENSE` and `README.md` under one
   versioned directory. Report the commit and release links.

For transient errors re-run failed jobs on the original run. The publisher
resumes its matching draft without replacing existing assets. Investigate
conflicting assets or drafts instead of overwriting them. If code needs a fix,
use a new commit and version. Do not report a push alone as a published release.
