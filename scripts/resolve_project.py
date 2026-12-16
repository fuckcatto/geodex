"""Resolve a trusted maintainer's build request; reject path traversal."""
import json
import os
import re
from pathlib import Path

root = Path.cwd().resolve()
project_id = os.environ.get("REQUEST_ID", "")
if not project_id:
    project_id = json.loads((root / "build-request.json").read_text())["id"]
if not isinstance(project_id, str) or not re.fullmatch(r"[1-9][0-9]{15,19}", project_id):
    raise SystemExit("Expected 16-20 digit string project ID")
project = root / "projects" / project_id
if project.resolve() != project or not project.is_dir():
    raise SystemExit("Invalid or missing project directory")
if any(p.is_symlink() for p in project.rglob("*")):
    raise SystemExit("Symlinks are not permitted in build input")
metadata = json.loads((project / "mod.json").read_text())
if metadata.get("geode", "").lstrip("v") != "6.0.0" or metadata.get("gd", {}).get("win") != "2.2091":
    raise SystemExit("Preview supports Geode 6.0.0 / GD 2.2091 on Windows only")
if not re.fullmatch(r"[a-z0-9_-]+\.[a-z0-9_.-]+", metadata.get("id", "")):
    raise SystemExit("Invalid mod ID")
for required in ("CMakeLists.txt", "logo.png", "about.md"):
    if not (project / required).is_file():
        raise SystemExit("Missing " + required)
if (project / "logo.png").read_bytes()[:8] != b"\x89PNG\r\n\x1a\n":
    raise SystemExit("logo.png must be PNG")
with open(os.environ["GITHUB_OUTPUT"], "a") as out:
    out.write("id=" + project_id + "\n")
print("Validated project", project_id)
