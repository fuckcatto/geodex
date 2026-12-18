import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"cloudflare"))
from publish import package,publish

class RegistrationConsentTests(unittest.TestCase):
    def fixture(self,root):
        (root/"mod.json").write_text(json.dumps({"id":"geodex.reviewfixture","name":"Review fixture","version":"v1.0.0","gd":{"win":"2.2091"},"geode":"6.0.0"}))
        (root/"logo.png").write_bytes(b"\x89PNG\r\n\x1a\n")
        (root/"about.md").write_text("First-party source review fixture")
        (root/"CMakeLists.txt").write_text("# fixture")
        (root/"src.cpp").write_text("// first-party sample")

    def test_new_publication_requires_hash_before_reservation(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d);self.fixture(path)
            with patch("publish.resolve_existing",return_value=None),patch("publish.call",side_effect=AssertionError("unexpected write")):
                with self.assertRaisesRegex(ValueError,"requires the reviewed archive SHA-256"):
                    publish(path,1)

    def test_explicit_id_conflict_cannot_reserve_or_return_wrong_id(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d);self.fixture(path)
            _,meta=package(path)
            existing=dict(meta,id="831850126053739999")
            with patch("publish.resolve_existing",return_value=existing),patch("publish.call",side_effect=AssertionError("duplicate reservation")):
                with self.assertRaisesRegex(ValueError,"different ID"):
                    publish(path,1,"831850126053739998",meta["sha256"])
                self.assertEqual(publish(path,1,existing["id"],meta["sha256"]),existing)

    def test_cli_requires_hash_before_lookup_or_source_read(self):
        script=Path(__file__).resolve().parents[1]/"cloudflare"/"publish.py"
        with tempfile.TemporaryDirectory() as d:
            missing=Path(d)/"no-such-source"
            result=subprocess.run([sys.executable,str(script),str(missing),"--publish-reviewed-public-source"],capture_output=True,text=True,timeout=10)
            self.assertEqual(result.returncode,2)
            self.assertIn("publication requires --expected-sha256",result.stderr)
            result=subprocess.run([sys.executable,str(script),str(missing),"--existing-id","831850126053739998"],capture_output=True,text=True,timeout=10)
            self.assertEqual(result.returncode,2)
            self.assertIn("--existing-id requires explicit publication consent",result.stderr)
