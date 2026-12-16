"""Verify the build artifact; produce an unpublished registry candidate."""
import hashlib
import json
import os
import re
import shutil
import zipfile
from pathlib import Path

def inspect(package, expected, project_id, commit, run_id):
    if not isinstance(project_id, str) or not re.fullmatch(r"[1-9][0-9]{15,19}", project_id):
        raise ValueError("Invalid project ID")
    if not re.fullmatch(r"[a-f0-9]{40}", commit) or not re.fullmatch(r"[0-9]+", run_id):
        raise ValueError("Invalid build provenance")
    if not 0 < package.stat().st_size <= 256 * 1024 * 1024:
        raise ValueError("Invalid package size")
    mod_id = expected["id"]
    if not re.fullmatch(r"[a-z0-9_-]+\.[a-z0-9_.-]+", mod_id):
        raise ValueError("Invalid mod ID")
    version = expected["version"].removeprefix("v")
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?", version):
        raise ValueError("Invalid version")
    with zipfile.ZipFile(package) as z:
        names = z.namelist()
        if len(set(names)) != len(names):
            raise ValueError("Duplicate package paths")
        if any(n.startswith(("/", "\\")) or "\\" in n or ".." in n.split("/") or ":" in n for n in names):
            raise ValueError("Unsafe package paths")
        if names.count("mod.json") != 1 or z.getinfo("mod.json").file_size > 1048576:
            raise ValueError("Missing/oversized metadata")
        metadata = json.loads(z.read("mod.json"))
        for key in ("id", "version", "geode", "gd"):
            if metadata.get(key) != expected.get(key):
                raise ValueError("Package metadata mismatch: " + key)
        dll = mod_id + ".dll"
        if dll not in names or z.getinfo(dll).file_size < 2:
            raise ValueError("Missing Windows binary")
        with z.open(dll) as f:
            if f.read(2) != b"MZ":
                raise ValueError("Not a PE binary")
    with package.open("rb") as f:
        digest = hashlib.file_digest(f, "sha256").hexdigest()
    return {
        "schema": 1, "id": project_id, "name": expected["name"],
        "modId": mod_id, "version": expected["version"], "gd": expected["gd"]["win"],
        "geode": expected["geode"], "platform": "win",
        "asset": f"https://github.com/fuckcatto/geodex/releases/download/project-{project_id}-v{version}/{mod_id}.geode",
        "sha256": digest, "commit": commit,
        "logs": f"https://github.com/fuckcatto/geodex/actions/runs/{run_id}",
        "runtimeTested": False
    }

def main():
    project_id = os.environ["PROJECT_ID"]
    if not re.fullmatch(r"[1-9][0-9]{15,19}", project_id):
        raise SystemExit("Invalid ID")
    project = Path("projects") / project_id
    expected = json.loads((project / "mod.json").read_text())
    package = project / "build-win" / (expected["id"] + ".geode")
    record = inspect(package, expected, project_id, os.environ["GITHUB_SHA"], os.environ["GITHUB_RUN_ID"])
    out = Path("dist")
    out.mkdir(exist_ok=True)
    shutil.copyfile(package, out / package.name)
    (out / "registry-candidate.json").write_text(json.dumps(record, indent=2) + "\n")
    print("Package verified; candidate is NOT a published registry entry.")
    print(json.dumps(record, indent=2))

if __name__ == "__main__":
    main()
