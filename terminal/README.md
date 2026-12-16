# Geodex Terminal
Windows PowerShell 5.1+; no compiler required. Preview, not yet tested on a real game installation.

Download the setup script for review:
```powershell
Invoke-WebRequest -UseBasicParsing 'https://raw.githubusercontent.com/fuckcatto/geodex/main/terminal/install.ps1' -OutFile "$HOME\geodex-install.ps1"
notepad "$HOME\geodex-install.ps1"
```
Review the source (including geodex.ps1), then run if trusted:
```powershell
& "$HOME\geodex-install.ps1"
```
If your PowerShell policy blocks scripts, don't weaken it. A signed distribution is planned. Reopen the terminal after setup.

Commands: install, update, uninstall, rollback, doctor, list, logs. Use a decimal-string project ID for all except doctor/list. Close the game before package changes. If multiple Steam installations exist, set GEODEX_GD_PATH to the desired game folder. The CLI verifies package metadata and SHA-256; it cannot guarantee safety or automatically confirm exact installed SDK/game version yet. Backups are package-only. Public registry is initially empty.
