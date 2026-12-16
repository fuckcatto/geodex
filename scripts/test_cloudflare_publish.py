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
