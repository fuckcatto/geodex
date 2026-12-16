"""Generate a WinGet manifest candidate from a built executable hash.
Not a published or validated package. Do not submit until a real release exists.
"""
import os
import re
from pathlib import Path

digest = os.environ["GEODEX_CANDIDATE_HASH"]
if not re.fullmatch(r"[A-Fa-f0-9]{64}", digest):
    raise ValueError("Invalid executable hash")
p = Path("manifests")
p.mkdir(exist_ok=True)
identifier = "Geodex.Geodex"
version = "0.1.0"
(p / f"{identifier}.yaml").write_text(f"""PackageIdentifier: {identifier}
PackageVersion: {version}
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.6.0
""", encoding="utf-8")
(p / f"{identifier}.installer.yaml").write_text(f"""PackageIdentifier: {identifier}
PackageVersion: {version}
InstallerType: portable
Commands:
- geodex
Installers:
- Architecture: x64
  InstallerUrl: https://github.com/fuckcatto/geodex/releases/download/cli-v{version}/geodex.exe
  InstallerSha256: {digest.upper()}
ManifestType: installer
ManifestVersion: 1.6.0
""", encoding="utf-8")
(p / f"{identifier}.locale.en-US.yaml").write_text(f"""PackageIdentifier: {identifier}
PackageVersion: {version}
PackageLocale: en-US
Publisher: Geodex
PackageName: Geodex
PackageUrl: https://fuckcatto.github.io/geodex/
ShortDescription: Project-ID based mod management for Geometry Dash and Geode.
License: See source repository
ManifestType: defaultLocale
ManifestVersion: 1.6.0
""", encoding="utf-8")
(p / "NOT-PUBLISHED.txt").write_text("Candidate only. Verify package ID availability, license, architecture, release asset URL, checksum, manifest validation and Windows installation before submission. Do not advertise an install command until accepted.\n",encoding="utf-8")
