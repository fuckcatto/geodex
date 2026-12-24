"""Read-only registration preflight for Dash Chaos and the public smoke fixture.

No Cloudflare credentials, reservations, uploads or game execution.
The smoke source download can renew that fixture's ordinary idle expiry.
"""
import hashlib
import io
import json
import sys
import urllib.error
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "cloudflare"))
from publish import PUBLIC, USER_AGENT, MAX_BYTES, review_plan

DASH_ID = "731850126053739885"
SMOKE_ID = "831850126053739888"
SMOKE_SHA = "51f6ec02279848119d75eb3d34fe11107206a26dfb9597de9b0ddbfebd370506"

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None

def get(path, limit):
    request = urllib.request.Request(PUBLIC + path, headers={"User-Agent": USER_AGENT})
    with urllib.request.build_opener(NoRedirect()).open(request, timeout=30) as response:
        data = response.read(limit + 1)
        if len(data) > limit:
            raise ValueError("oversized response")
        return data

def metadata(project_id):
    try:
        return json.loads(get(project_id, 16384))
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise

def main():
    plan = review_plan(ROOT / "projects" / DASH_ID)
    source = plan["source"]
    if source["modId"] != "formline.dash-chaos" or source["version"] != "v0.5.3":
        raise ValueError("unexpected Dash Chaos source identity")
    direct = metadata(DASH_ID)
    found = plan["existing"]
    if direct is not None:
        if not found or found["id"] != DASH_ID:
            raise ValueError("original ID is registered to a different identity")
        for key in ("id", "sha256", "bytes", "modId", "version"):
            if direct[key] != found[key]:
                raise ValueError("original ID and fingerprint lookup disagree")
    elif found:
        raise ValueError("identical source already registered under another ID; reuse it")
    print(json.dumps({"dashChaos": {"originalId": DASH_ID, "source": source,
        "fileCount": len(plan["files"]), "publicState": plan["status"],
        "originalIdPublicLookup": "found" if direct else "not found",
        "registrationPerformed": False}}, indent=2))
    smoke = metadata(SMOKE_ID)
    if not smoke or smoke.get("sha256") != SMOKE_SHA or smoke.get("modId") != "geodex.smoke" or smoke.get("compiled") is not False:
        raise ValueError("pinned runtime fixture unavailable or unexpected")
    raw = get(SMOKE_ID + "/source", MAX_BYTES)
    if len(raw) != smoke["bytes"] or hashlib.sha256(raw).hexdigest() != SMOKE_SHA:
        raise ValueError("smoke source identity mismatch")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        code = z.read("src/main.cpp").decode("utf-8")
        if "Geodex compiler smoke test" not in code:
            raise ValueError("expected smoke log marker missing")
    print(json.dumps({"runtimeFixture": {"id": SMOKE_ID, "sourceSha256": SMOKE_SHA,
        "verifiedSource": True, "marker": "Geodex compiler smoke test",
        "gameLaunched": False, "runtimeTested": False}}, indent=2))

if __name__ == "__main__":
    main()
