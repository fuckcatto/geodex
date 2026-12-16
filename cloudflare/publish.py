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
import zipfile
from pathlib import Path

MAX_BYTES = 512 * 1024
MAX_EXPANDED = 16 * 1024 * 1024
BUDGET = 700_000_000
TTL_DAYS = 14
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

def publish(root,days):
    raw,meta=package(root)
    if not 1<=days<=TTL_DAYS: raise ValueError("retention must be 1–14 days")
    account=os.environ["GEODEX_CF_ACCOUNT"]
    namespace=os.environ["GEODEX_CF_NAMESPACE"]
    if not all(re.fullmatch(r"[a-f0-9]{32}",x) for x in (account,namespace)):
        raise ValueError("invalid Cloudflare identifiers")
    url=f"{API}/accounts/{account}/storage/kv/namespaces/{namespace}"
    # Single authorized publisher only: KV is eventually consistent, not an atomic quota ledger.
    # Fail closed for unexpected keys/metadata; free-plan limits remain the provider's backstop.
    used=0; keys=set(); cursor=""
    while True:
        from urllib.parse import urlencode
        r=call(url+"/keys?"+urlencode({"limit":1000,**({"cursor":cursor} if cursor else {})}))
        for key in r["result"]:
            name=key["name"]
            if not name.startswith("project:") or not isinstance(key.get("metadata",{}).get("bytes"),int):
                raise ValueError("unexpected namespace entry; inspect storage before publishing")
            size=key["metadata"]["bytes"]
            if not 0<size<=MAX_BYTES: raise ValueError("invalid stored size")
            used+=size+2048
            keys.add(name)
        cursor=r.get("result_info",{}).get("cursor","")
        if not cursor: break
    if used+len(raw)+2048>BUDGET:
        raise ValueError("Geodex storage budget reached")
    id=str(secrets.randbelow(9*10**17)+10**17)
    while "project:"+id in keys:
        id=str(secrets.randbelow(9*10**17)+10**17)
    meta.update(id=id,expiresAt=int(time.time())+days*86400)
    metadata=json.dumps(meta,separators=(",",":"),ensure_ascii=False).encode()
    if len(metadata)>1024: raise ValueError("metadata too large")
    boundary=secrets.token_hex(24)
    body=(f'--{boundary}\r\nContent-Disposition: form-data; name="value"; filename="source.zip"\r\nContent-Type: application/octet-stream\r\n\r\n'.encode()+raw+
          f'\r\n--{boundary}\r\nContent-Disposition: form-data; name="metadata"\r\n\r\n'.encode()+metadata+f'\r\n--{boundary}--\r\n'.encode())
    from urllib.parse import quote
    call(url+"/values/"+quote("project:"+id,safe="")+"?expiration="+str(meta["expiresAt"]),"PUT",body,"multipart/form-data; boundary="+boundary)
    return meta

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("source",type=Path)
    p.add_argument("--days",type=int,default=TTL_DAYS)
    p.add_argument("--publish-reviewed-public-source",action="store_true",help="Confirm source was reviewed and explicitly authorized for public distribution")
    args=p.parse_args()
    if args.publish_reviewed_public_source:
        print(json.dumps(publish(args.source,args.days),indent=2))
    else:
        raw,meta=package(args.source)
        print(json.dumps(meta,indent=2))
        print("Dry run only; not published or compiled.")
