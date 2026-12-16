# Package manager distribution

Scoop is the primary preview distribution. This repository is its own custom bucket; the published manifest lives at `bucket/geodex.json`. The native x64 Windows executable is a developer preview, not a signed or runtime-validated stable release.

The Scoop preview workflow builds the exact commit, runs Go unit tests, checks the native help/version/list commands, publishes an immutable prerelease asset, downloads it again, compares SHA-256, and exercises Scoop install and uninstall in Windows CI before committing the manifest. No installer or elevation hooks are included.

Once the manifest exists and the publication workflow succeeds, users who already have Scoop can run:

```powershell
scoop bucket add geodex https://github.com/fuckcatto/geodex.git
scoop install geodex/geodex
geodex --version
```

Use `scoop update geodex` for later published versions. Scoop installs the CLI, not Geometry Dash, Geode, Podman, or user mods. The compiler requires separately approved setup. Source registry access and real game runtime verification are independent release gates.

WinGet and Chocolatey stable distribution remain deferred. Do not submit the draft WinGet manifests until the release, licensing, clean Windows and game compatibility gates pass. Never disable security checks or bypass execution policy to run the preview.
