# Geodex Windows preview validation — v0.1.0

Status: developer preview; Windows executable tested, native mod runtime not yet tested.

## Pinned evidence

Code commit: `b044ccfd0347a6140a914a7900a603cf3ef3a970`.

- [Windows CLI](https://github.com/fuckcatto/geodex/actions/runs/49713654771): passed; unit tests, executable, staged help/version/list, checksum verification.
- [Site and registry](https://github.com/fuckcatto/geodex/actions/runs/49713654594): passed.
- [Offline and live integration](https://github.com/fuckcatto/geodex/actions/runs/49713654592): passed both actual compile tests and mock installation.

Artifact: geodex-native-preview, ID 16960717701, 2,913,736 bytes, ZIP SHA-256 `364bf28af52490c1c0cfebf3a3b5bb4c58f93dc40cd9b9bcd2b622fe90be5b77`. This is the archive hash, not the executable hash. The executable's hash is in the included SHA256SUMS.txt. The artifact was generated and tested in Windows CI; no stable release or signed installer is being published here.

## Observed CI timings

| Stage | Time |
| --- | ---: |
| Prepare SDK after pulling base image | 94.5158 s |
| First offline fixture compile | 77.0505 s |
| Offline fixture cache verification | 560.092 us |
| Live Cloudflare lookup | 332.472855 ms |
| Live source download and compile | 85.7317 s |
| Live cached build | 589.745 us |
| Live mock install and verification | 1.533522 ms |

Times are from the Linux runner, not a Windows benchmark. Initial image download is excluded from preparation. A cached lookup does not include a fresh remote metadata request. A real game was not launched.

## Controlled first-party smoke project

ID `831850126053739888`, source bytes 1216, source SHA-256 `51f6ec02279848119d75eb3d34fe11107206a26dfb9597de9b0ddbfebd370506`. The live integration compiled and installed a package into a temporary mock game directory with SHA-256 `e313399b9383ab1289b3e1feb6af8c1b480bf5c7f5ba05d5da1d8edc389d0022`. This package hash is an observed CI result, not a promise of byte-identical Windows rebuilds. The source only logs a smoke-test message and has no gameplay hooks. Source fixture expires after 24 hours of inactivity; do not use an arbitrary replacement ID if it expires. The fixture was seeded through the authenticated maintenance path, not the public upload API.

## Real Windows test checklist

Use a test installation of legitimately installed Geometry Dash 2.2091 with official Geode 6.0.0. Do not use an incompatible game or loader. Back up personal saves and existing mods first. The native CLI does not yet independently verify the installed versions.

1. Download the pinned candidate from the Windows CI run above. Check the archive digest and executable SHA-256 against the supplied values, inspect the source, and extract to a separate folder. Do not disable antivirus, security policy or warnings to run a candidate. Stop if your machine's security checks reject it.
2. In that folder, run `geodex.exe --version` and `geodex.exe doctor` using the explicit local path from PowerShell. Confirm the expected game and mods folders and manually confirm versions. If necessary set GEODEX_GD_PATH to your intended test installation. Do not target a different installation.
3. If a suitable local Linux container engine is not ready, review the managed setup using `geodex.exe compiler setup`. Podman/WSL2 may require a restart and administrator approval. This route has not passed clean Windows installation testing; stop and capture errors instead of bypassing prerequisites.
4. Resolve the controlled test project, review its source and confirm the source hash before allowing a build. Use `geodex.exe build 831850126053739888` first, not install. Record time and build log. Repeat only if the first build succeeds; record cache hit.
5. Close the game. Use `geodex.exe install 831850126053739888` only if the exact smoke source, versions, and package verification match. This should reuse the local verified build. Stop if an unmanaged mod already exists or the game is open.
6. Launch the game normally, inspect the Geode log for the first-party smoke message, and check that the game loads without errors. Do not load other unknown native mods for this test.
7. Close the game, uninstall the test mod through Geodex, and check that unrelated packages and saves are untouched. Record any errors. Repeat on a clean test environment before promoting the candidate.

## Release gates remaining

- Clean Windows managed compiler setup and actual Windows compilation with Podman.
- Real game smoke test and safe uninstall; update and rollback coverage.
- Automatic target version detection.
- Public scoped upload authorization lifecycle and expiry cleanup verification.
- Distribution signing and WinGet publication.

No billing changes or website redesign are included. All results refer to the pinned code commit; documentation changes do not rebuild or replace its artifact.
