"""Maintainer-only compact source publisher. Never exposes credentials to users."""
import argparse
import hashlib
import io
import json
import os
import re
import secrets
import stat
import time
import unicodedata
import urllib.request
import urllib.error
import zipfile
from pathlib import Path

MAX_BYTES = 512 * 1024
MAX_EXPANDED = 16 * 1024 * 1024
BUDGET = 700_000_000
TTL_DAYS = 1
MAX_FILES = 256
API = "https://api.cloudflare.com/client/v4"
SKIP = {".git", ".github", ".cache", ".vs", ".vscode", "build", "build-win", "dist", "node_modules", "__pycache__", "cmake-build-debug", "cmake-build-release"}
EXT = {".cpp", ".cc", ".c", ".h", ".hh", ".hpp", ".inl", ".cmake", ".json", ".md", ".txt", ".png", ".jpg", ".jpeg", ".webp", ".ogg", ".wav", ".mp3", ".plist", ".fnt", ".ttf", ".glsl", ".frag", ".vert"}
REQUIRED = {"CMakeLists.txt", "mod.json", "logo.png", "about.md"}
ID = re.compile(r"[1-9][0-9]{15,19}")
MOD = re.compile(r"[a-z0-9_-]+\.[a-z0-9_.-]+")
VERSION = re.compile(r"v?\d+\.\d+\.\d+(?:[-+][a-zA-Z0-9.-]+)?")
DEVICE = re.compile(r"(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)")
def package(root):
    root = Path(root).resolve(strict=True)
    files = {}
    total = 0
    seen = set()
    for folder, dirs, names in os.walk(root, followlinks=False):
        for d in dirs:
            if (Path(folder)/d).is_symlink():
                raise ValueError("symlink directory")
        dirs[:] = sorted(d for d in dirs if d not in SKIP and not d.startswith("."))
        for name in sorted(names):
            p = Path(folder)/name
            if p.is_symlink() or not stat.S_ISREG(p.stat().st_mode):
                raise ValueError("non-regular file")
            rel = p.relative_to(root).as_posix()
            parts = rel.split("/")
            if any(x.startswith(".") or x.endswith((" ", ".")) or DEVICE.match(x) or re.search(r'[<>:"\\|?*\x00-\x1f]', x) for x in parts):
                raise ValueError("unsafe path: "+rel)
            if p.suffix.lower() not in EXT and name not in REQUIRED:
                continue
            if rel.casefold() in seen:
                raise ValueError("case-colliding file")
            seen.add(rel.casefold())
            total += p.stat().st_size
            if total > MAX_EXPANDED or len(files)>=MAX_FILES:
                raise ValueError("source exceeds expanded size/file limit")
            files[rel] = p.read_bytes()
    if not REQUIRED <= files.keys():
        raise ValueError("missing required files: "+str(REQUIRED-files.keys()))
    if not files["logo.png"].startswith(b"\x89PNG\r\n\x1a\n"):
        raise ValueError("invalid logo")
    m=json.loads(files["mod.json"])
    name, mod, version=m.get("name"),m.get("id"),m.get("version")
    if not isinstance(name,str) or not 0<len(name)<=120 or any(unicodedata.category(c).startswith("C") for c in name):
        raise ValueError("invalid name")
    if not isinstance(mod,str) or len(mod)>100 or not MOD.fullmatch(mod) or ".." in mod or mod.endswith(".") or DEVICE.match(mod):
        raise ValueError("invalid mod ID")
    if not isinstance(version,str) or len(version)>80 or not VERSION.fullmatch(version):
        raise ValueError("invalid version")
    if m.get("gd",{}).get("win")!="2.2091" or str(m.get("geode","")).lstrip("v")!="6.0.0":
        raise ValueError("unsupported target")
    b=io.BytesIO()
    with zipfile.ZipFile(b,"w",compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
        for rel,data in sorted(files.items()):
            zi=zipfile.ZipInfo(rel,(1980,1,1,0,0,0))
            zi.compress_type=zipfile.ZIP_DEFLATED
            zi.external_attr=0o100644<<16
            z.writestr(zi,data,compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
    raw=b.getvalue()
    if len(raw)>MAX_BYTES:
        raise ValueError("archive exceeds 512 KiB; remove unnecessary files, not quality")
    return raw, {"schema":1,"name":name,"modId":mod,"version":version,"platform":"win","gd":"2.2091","geode":"6.0.0","status":"source-reviewed","sha256":hashlib.sha256(raw).hexdigest(),"bytes":len(raw)}

def call(url,method="GET",body=None,content_type=None):
    token=os.environ["GEODEX_CF_TOKEN"]
    headers={"Authorization":"Bearer "+token}
    if content_type: headers["Content-Type"]=content_type
    req=urllib.request.Request(url,data=body,headers=headers,method=method)
    with urllib.request.urlopen(req,timeout=30) as response:
        result=json.load(response)
    if not result.get("success"): raise RuntimeError("Cloudflare rejected request")
    return result

PUBLIC = "https://geodex-api.formline-app-d6e2.workers.dev/v1/projects/"
USER_AGENT = "Geodex-Publisher/1.0 (+https://geodex.work/)"

def resolve_existing(meta):
    """Read-only exact-content lookup; no expiry renewal."""
    try:
        req=urllib.request.Request(PUBLIC+"resolve/"+meta["sha256"],headers={"User-Agent":USER_AGENT})
        with urllib.request.urlopen(req,timeout=30) as response:
            found=json.load(response)
    except urllib.error.HTTPError as e:
        if e.code==404: return None
        raise
    if not isinstance(found.get("id"),str) or not ID.fullmatch(found["id"]) or found.get("status")!="source-reviewed" or found.get("compiled") is not False or found.get("expiresAt",0)<=time.time():
        raise RuntimeError("invalid existing project receipt")
    for key in ("sha256","bytes","modId","version","platform","gd","geode","name"):
        if found.get(key)!=meta[key]: raise RuntimeError("existing project identity mismatch")
    return found

def review_plan(root):
    """Read-only manifest of the exact archive; no credentials or reservation."""
    raw,meta=package(root)
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        files=[{"path":f.filename,"bytes":f.file_size,"sha256":hashlib.sha256(archive.read(f)).hexdigest()} for f in archive.infolist()]
    existing=resolve_existing(meta)
    return {"status":"already-registered" if existing else "not-registered",
            "source":meta,"files":files,"existing":existing,
            "compiled":False,"runtimeTested":False}

def publish(root,days,project_id=None,expected_sha=None):
    raw,meta=package(root)
    if expected_sha is not None and (not re.fullmatch(r"[a-f0-9]{64}",expected_sha) or meta["sha256"]!=expected_sha):
        raise ValueError("reviewed source hash changed; review the exact new archive before publication")
    if days!=1: raise ValueError("retention is 24 hours after last download")
    if project_id is not None and not ID.fullmatch(project_id): raise ValueError("invalid existing project ID")
    requested_id=project_id
    existing=resolve_existing(meta)
    if existing:
        if requested_id and existing["id"]!=requested_id:
            raise ValueError("exact reviewed source is already registered under a different ID; refusing duplicate registration")
        return existing
    if expected_sha is None:
        raise ValueError("new publication requires the reviewed archive SHA-256")
    account=os.environ["GEODEX_CF_ACCOUNT"]
    database=os.environ["GEODEX_CF_DATABASE"]
    if not re.fullmatch(r"[a-f0-9]{32}",account) or not re.fullmatch(r"[a-f0-9-]{36}",database):
        raise ValueError("invalid Cloudflare identifiers")
    url=f"{API}/accounts/{account}/d1/database/{database}/query"
    now=int(time.time())
    project_id=project_id or str(secrets.randbelow(9*10**17)+10**17)
    token=secrets.token_hex(32)
    meta.update(id=project_id,expiresAt=now+days*86400)
    metadata=json.dumps(meta,separators=(",",":"),ensure_ascii=False)
    if len(metadata.encode())>1024: raise ValueError("metadata too large")
    # The database trigger enforces both storage and rolling daily reservation quotas atomically.
    sql="INSERT INTO reservations(id,token_hash,sha256,bytes,metadata,issued_at,upload_until,expires_at) VALUES(?,?,?,?,?,?,?,?)"
    params=[project_id,hashlib.sha256(token.encode()).hexdigest(),meta["sha256"],str(len(raw)),metadata,str(now),str(now+600),str(meta["expiresAt"])]
    try:
        result=call(url,"POST",json.dumps({"sql":sql,"params":params}).encode(),"application/json")
        if not result["result"][0]["success"]: raise RuntimeError("reservation rejected")
    except (RuntimeError, urllib.error.HTTPError):
        existing=resolve_existing(meta)
        if existing:
            if requested_id and existing["id"]!=requested_id:
                raise ValueError("exact reviewed source is already registered under a different ID; refusing duplicate registration")
            return existing
        raise
    # The only credential sent to the Worker is the scoped, single-use token.
    target="https://geodex-api.formline-app-d6e2.workers.dev/v1/projects/"+project_id+"/source"
    req=urllib.request.Request(target,data=raw,method="POST",headers={"Authorization":"Bearer "+token,"Content-Type":"application/zip","User-Agent":USER_AGENT})
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self,*args,**kwargs): return None
    with urllib.request.build_opener(NoRedirect()).open(req,timeout=30) as response:
        if response.status!=201: raise RuntimeError("unexpected upload response")
        published=json.load(response)
    if published.get("id")!=project_id or published.get("sha256")!=meta["sha256"] or published.get("status")!="source-reviewed":
        raise RuntimeError("invalid publication receipt")
    # A write receipt alone is not proof of public availability. Re-resolve
    # the exact bytes without downloading source or refreshing its expiry.
    confirmed=resolve_existing(meta)
    if confirmed is None or confirmed["id"]!=project_id:
        raise RuntimeError("upload acknowledged but public registration unconfirmed; retry read-only resolution, do not reserve again")
    return confirmed

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("source",type=Path)
    p.add_argument("--resolve",action="store_true",help="Read-only lookup of identical reviewed source")
    p.add_argument("--plan",action="store_true",help="Read-only exact archive inventory, fingerprint and existing-ID lookup")
    p.add_argument("--existing-id",help="Maintainer-confirmed unpublished legacy ID")
    p.add_argument("--days",type=int,default=TTL_DAYS)
    p.add_argument("--expected-sha256",help="Bind publication to the exact reviewed archive fingerprint from the dry run")
    p.add_argument("--publish-reviewed-public-source",action="store_true",help="Confirm source was reviewed and explicitly authorized for public distribution")
    args=p.parse_args()
    if args.expected_sha256 and not args.publish_reviewed_public_source: p.error("--expected-sha256 requires explicit publication consent")
    if args.publish_reviewed_public_source and not args.expected_sha256: p.error("publication requires --expected-sha256 from the exact source review plan")
    if args.existing_id and not args.publish_reviewed_public_source: p.error("--existing-id requires explicit publication consent")
    if args.plan:
        if args.resolve or args.publish_reviewed_public_source or args.existing_id: p.error("--plan is read-only and cannot be combined with publication or --resolve")
        print(json.dumps(review_plan(args.source),indent=2))
    elif args.resolve:
        if args.publish_reviewed_public_source or args.existing_id: p.error("--resolve is read-only")
        _,meta=package(args.source)
        print(json.dumps(resolve_existing(meta) or {"status":"not-registered","sha256":meta["sha256"]},indent=2))
    elif args.publish_reviewed_public_source:
        print(json.dumps(publish(args.source,args.days,args.existing_id,args.expected_sha256),indent=2))
    else:
        raw,meta=package(args.source)
        print(json.dumps(meta,indent=2))
        print("Dry run only; not published or compiled.")
