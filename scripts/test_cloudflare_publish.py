import sys
import tempfile
import unittest
from pathlib import Path
import json, zipfile, io
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"cloudflare"))
from publish import package,MAX_BYTES
class PublisherTests(unittest.TestCase):
    def fixture(self,root):
        (root/"mod.json").write_text(json.dumps({"id":"test.preview","name":"Fixture","version":"v1.0.0","gd":{"win":"2.2091"},"geode":"6.0.0"}))
        (root/"logo.png").write_bytes(b"\x89PNG\r\n\x1a\n")
        (root/"about.md").write_text("test")
        (root/"CMakeLists.txt").write_text("# fixture")
        (root/"src.cpp").write_text("// example")
        (root/"build").mkdir()
        (root/"build"/"large.bin").write_bytes(b"junk")
    def test_deterministic(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p)
            a,m=package(p);b,n=package(p)
            self.assertEqual(a,b);self.assertEqual(m,n)
            self.assertEqual(m["bytes"],len(a))
            with zipfile.ZipFile(io.BytesIO(a)) as z:
                self.assertNotIn("build/large.bin",z.namelist())
                self.assertEqual(z.read("src.cpp"),b"// example")
    def test_bad_target(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);(p/"mod.json").write_text("{}")
            with self.assertRaises(ValueError):package(p)
    def test_oversize(self):
        import random
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p)
            (p/"asset.png").write_bytes(random.Random(7).randbytes(MAX_BYTES+100))
            with self.assertRaises(ValueError):package(p)

    def test_dash_chaos_existing_source(self):
        from publish import publish
        from unittest.mock import patch
        import time
        path=Path("projects/731850126053739885")
        raw,meta=package(path)
        self.assertEqual(meta["modId"],"formline.dash-chaos")
        self.assertEqual(meta["version"],"v0.5.3")
        existing=dict(meta,id="731850126053739885",compiled=False,expiresAt=int(time.time())+600)
        with patch("publish.resolve_existing",return_value=existing), patch("publish.call",side_effect=AssertionError("duplicate reservation")):
            self.assertEqual(publish(path,1)["id"],existing["id"])
        self.assertEqual(package(path)[1]["sha256"],meta["sha256"])
    def test_lookup_missing_and_error_distinct(self):
        from publish import resolve_existing
        from unittest.mock import patch
        from urllib.error import HTTPError
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);_,meta=package(p)
            with patch("publish.urllib.request.urlopen",side_effect=HTTPError("url",404,"not found",{},None)):
                self.assertIsNone(resolve_existing(meta))
            with patch("publish.urllib.request.urlopen",side_effect=HTTPError("url",503,"unavailable",{},None)):
                with self.assertRaises(HTTPError):resolve_existing(meta)

    def test_review_hash_change_blocks_before_network(self):
        from publish import publish
        from unittest.mock import patch
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);_,meta=package(p)
            (p/"src.cpp").write_text("// changed after review")
            with patch("publish.resolve_existing",side_effect=AssertionError("lookup before hash check")), patch("publish.call",side_effect=AssertionError("reservation before hash check")):
                with self.assertRaisesRegex(ValueError,"reviewed source hash changed"):
                    publish(p,1,expected_sha=meta["sha256"])

    def test_review_plan_inventory_and_reuse(self):
        from publish import review_plan
        from unittest.mock import patch
        import hashlib
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);_,meta=package(p)
            existing=dict(meta,id="731850126053739885",compiled=False)
            with patch("publish.resolve_existing",return_value=existing), patch("publish.call",side_effect=AssertionError("unexpected reservation")):
                plan=review_plan(p)
            self.assertEqual(plan["status"],"already-registered")
            self.assertEqual(plan["existing"]["id"],existing["id"])
            self.assertEqual(plan["source"]["sha256"],meta["sha256"])
            entry=next(f for f in plan["files"] if f["path"]=="src.cpp")
            self.assertEqual(entry["sha256"],hashlib.sha256(b"// example").hexdigest())
            self.assertNotIn("build/large.bin",[f["path"] for f in plan["files"]])
            with patch("publish.resolve_existing",return_value=None):
                self.assertEqual(review_plan(p)["status"],"not-registered")

    def test_review_plan_outage_not_absence(self):
        from publish import review_plan
        from unittest.mock import patch
        from urllib.error import HTTPError
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p)
            with patch("publish.resolve_existing",side_effect=HTTPError("url",503,"unavailable",{},None)):
                with self.assertRaises(HTTPError):review_plan(p)

    def test_publication_confirmation_failure_does_not_reserve_again(self):
        from publish import publish
        from unittest.mock import patch,MagicMock
        import time
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);_,meta=package(p)
            project_id="731850126053739885"
            response=MagicMock();response.status=201
            response.read.return_value=json.dumps({"id":project_id,"sha256":meta["sha256"],"status":"source-reviewed"}).encode()
            opener=MagicMock();opener.open.return_value.__enter__.return_value=response
            env={"GEODEX_CF_ACCOUNT":"a"*32,"GEODEX_CF_DATABASE":"b"*36}
            with patch.dict("os.environ",env),patch("publish.resolve_existing",side_effect=[None,None]) as lookup,patch("publish.call",return_value={"result":[{"success":True}]}) as reservation,patch("publish.urllib.request.build_opener",return_value=opener):
                with self.assertRaisesRegex(RuntimeError,"public registration unconfirmed"):
                    publish(p,1,project_id,meta["sha256"])
                self.assertEqual(reservation.call_count,1)
                self.assertEqual(lookup.call_count,2)

    def test_publication_returns_confirmed_identity(self):
        from publish import publish
        from unittest.mock import patch,MagicMock
        import time
        with tempfile.TemporaryDirectory() as d:
            p=Path(d);self.fixture(p);raw,meta=package(p)
            project_id="731850126053739885"
            receipt=dict(meta,id=project_id,compiled=False,expiresAt=int(time.time())+600)
            response=MagicMock();response.status=201
            response.read.return_value=json.dumps({"id":project_id,"sha256":meta["sha256"],"status":"source-reviewed"}).encode()
            opener=MagicMock();opener.open.return_value.__enter__.return_value=response
            env={"GEODEX_CF_ACCOUNT":"a"*32,"GEODEX_CF_DATABASE":"b"*36}
            with patch.dict("os.environ",env),patch("publish.resolve_existing",side_effect=[None,receipt]) as lookup,patch("publish.call",return_value={"result":[{"success":True}]}) as reservation,patch("publish.urllib.request.build_opener",return_value=opener):
                self.assertEqual(publish(p,1,project_id,meta["sha256"]),receipt)
                self.assertEqual(reservation.call_count,1)
                self.assertEqual(lookup.call_count,2)
                request=opener.open.call_args.args[0]
                self.assertEqual(request.data,raw)
                self.assertEqual(request.method,"POST")
