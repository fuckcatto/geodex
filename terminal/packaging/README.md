# Package manager distribution

Target: WinGet first, Chocolatey second. The Windows native Go CLI is a preview replacement for the PowerShell CLI; it has the same seven commands and uses compatible local project state. It does not execute a downloaded setup script or change execution policy.

The native CLI workflow builds a Windows executable, runs unit tests and help/list smoke checks, hashes the executable, and creates a draft WinGet manifest. Artifacts are for review, not public releases.

## Release gate
1. Confirm license and package identifier availability.
2. Review native implementation and dependencies. Test install, update, rollback, removal and detection on a real Windows Geometry Dash installation with a trusted test mod. Confirm Windows architecture and manifest fields.
3. Publish an immutable release asset `geodex.exe` tagged `cli-v0.1.0`. Verify the actual release download SHA-256 matches the candidate; consider Authenticode signing before public distribution.
4. Validate and submit the manifest to [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) via the official process. A manifest file in this repo alone does not make a package available.
5. Only after acceptance and clean installation verification, show the final `winget install` command on the website.
6. For Chocolatey, prepare a reviewed portable package containing the same verified executable, choose the package ID and license, and submit to its community moderation process. Do not advertise that command until published.

A package manager does not make software automatically safe. Never bypass script policies, malware detection or signing warnings. No publishing credentials belong in source control. No packages have been submitted by this commit.
