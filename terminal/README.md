# Geodex Terminal
Windows PowerShell 5.1+; no compiler required. Preview, not yet tested on a real game installation.

The public package-manager distribution is pending. See [native CLI release plan](packaging/README.md). The following legacy developer-preview setup is not the public installation method.

Paste the single setup command into PowerShell only after reviewing the repository. It downloads a fresh installer, opens it for review, and asks before execution. The installer also asks before installing its CLI.
```powershell
& { $p = Join-Path $env:TEMP ('geodex-' + [guid]::NewGuid().ToString('N') + '.ps1'); Invoke-WebRequest -UseBasicParsing 'https://raw.githubusercontent.com/fuckcatto/geodex/main/terminal/install.ps1' -OutFile $p -ErrorAction Stop; Start-Process notepad.exe -ArgumentList ('"' + $p + '"') -Wait; if ((Read-Host 'Run reviewed installer? [y/N]') -eq 'y') { & $p } }
```
If your PowerShell policy blocks scripts, don't weaken it. A signed distribution is planned. Reopen the terminal after setup.

Commands: install, update, uninstall, rollback, doctor, list, logs. Use a decimal-string project ID for all except doctor/list. Close the game before package changes. If multiple Steam installations exist, set GEODEX_GD_PATH to the desired game folder. The CLI verifies package metadata and SHA-256; it cannot guarantee safety or automatically confirm exact installed SDK/game version yet. Backups are package-only. Public registry is initially empty.

Cloudflare IDs: the native developer preview adds `geodex build <id>` and a local-build branch for `geodex install <id>`. Requires a local Linux container engine (Docker or experimental managed Podman), explicitly approved SDK preparation on first use, and reviewed source. No network or host mounts during compilation; dependencies missing from the image cause a fail-closed build. The output is checked before installation and retained locally. The build log is available with `geodex logs <id>`. Linux container compilation and a live Cloudflare ID-to-mock-install test have passed for the pinned candidate; actual game loading on Windows remains unverified. See ../cloudflare/README.md.

The compiler preview also recognizes a local Podman Linux engine (experimental). Set `GEODEX_CONTAINER_ENGINE=podman` to select it explicitly. Windows Podman requires a running Linux VM (usually WSL2), so this removes the Docker Desktop dependency but not virtualization setup. The offline integration workflow exercises the same production compiler path using a controlled first-party sample; it never runs or installs the resulting DLL. Source packages with dependencies unavailable offline fail closed. No hosted build service, privileged container or host compilation fallback is enabled.

### Managed compiler setup (experimental)
Run `geodex compiler setup` in the native CLI preview to install the official Podman CLI via WinGet with explicit consent, create/start the dedicated rootless `geodex-builder` Linux machine without switching the existing default connection, and fetch the pinned official Geode compiler image. Reopening the terminal, WSL2 prerequisites or a restart may be necessary. Docker Desktop is not required for this route. The native CLI reuses the managed machine and image; each compilation uses a fresh engine-owned volume and no host directory mounts or network. The offline volume path passed on the Linux CI runner; clean Windows managed setup remains unverified. Do not treat this preview as a released compiler.

### Dependency preparation and package reuse
The official base image is pinned by digest. A deterministic, first-party seed is built online once to populate the SDK dependency cache in a derived local image. No downloaded user source enters this preparation step. User builds run offline in disposable volumes against the prepared image, without host directory mounts. A per-project receipt keyed by the compiler recipe and source SHA-256 allows a previously compiled package to be reused after rechecking its hash and metadata. If the receipt or package is corrupt it is not reused. The compiler integration test now also installs the real compiled package into a temporary mock game directory (no DLL execution). This is a preview; real Windows game loading and setup on clean Windows still require separate verification. The live ID-to-mock-install path passed on Linux CI.

### Offline generator and live smoke test
The first-party SDK seed preserves the bindings generator in the prepared image and explicitly selects the verified bindings revision. Per-project builds restore the generator into their disposable volume and disable its download. The integration test reports SDK preparation, first compile, verified cache reuse, and mock installation timings. A maintainer-only `[live-smoke]` commit triggers a one-time test against a known-hash public Cloudflare fixture, using the real lookup/download/build path without executing any DLL. The fixture expires after inactivity. The direct authenticated fixture seed is test-only, not verification of the public upload endpoint. Do not infer actual game compatibility from mock installation.

### Verified developer preview
See [Windows preview validation](packaging/preview-validation.md) for the pinned candidate, measured benchmarks, and real game test procedure. Do not advertise the preview as a stable release or publish the WinGet manifest until the remaining release gates pass.
