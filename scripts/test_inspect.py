import json
import tempfile
import unittest
import zipfile
from pathlib import Path
from inspect_build import inspect

class PackageTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.path = Path(self.tmp.name) / "test.geode"
        self.meta = {"id": "test.demo", "name": "Demo", "version": "v1.0.0", "geode": "6.0.0", "gd": {"win": "2.2091"}}
    def tearDown(self):
        self.tmp.cleanup()
    def package(self, extra=None, dll=b"MZtest", meta=None):
        with zipfile.ZipFile(self.path, "w") as z:
            z.writestr("mod.json", json.dumps(meta or self.meta))
            z.writestr("test.demo.dll", dll)
            if extra: z.writestr(extra, "test")
    def run_inspect(self, project_id="99248098245006133"):
        return inspect(self.path, self.meta, project_id, "a"*40, "123")
    def test_valid_metadata(self):
        self.package()
        r = self.run_inspect()
        self.assertEqual(r["id"], "99248098245006133")
        self.assertFalse(r["runtimeTested"])
        self.assertEqual(len(r["sha256"]), 64)
    def test_path_traversal(self):
        self.package("../bad")
        with self.assertRaises(ValueError): self.run_inspect()
    def test_invalid_binary(self):
        self.package(dll=b"not PE")
        with self.assertRaises(ValueError): self.run_inspect()
    def test_mismatch(self):
        self.package(meta={**self.meta, "version": "v2.0.0"})
        with self.assertRaises(ValueError): self.run_inspect()
    def test_invalid_id(self):
        self.package()
        with self.assertRaises(ValueError): self.run_inspect("../other")

if __name__ == "__main__":
    unittest.main()
