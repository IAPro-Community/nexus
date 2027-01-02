"""The published module, never the checkout, must supply license evidence."""

import runpy
import tempfile
import unittest
from pathlib import Path

inventory = runpy.run_path(str(Path(__file__).with_name("gen-license-inventory.py")))
find_license = inventory["find_license"]


class ModuleEvidence(unittest.TestCase):
    def test_empty_module_path_does_not_use_repository_license(self):
        self.assertEqual(find_license(Path("")), ("MISSING SOURCE", ""))

    def test_readme_requires_unambiguous_license_section(self):
        with tempfile.TemporaryDirectory() as root:
            module = Path(root)
            readme = module / "README.md"
            for text in ("Usage of MIT libraries", "## License\nMIT or GPL", "## License\nMIT\nsubject to exceptions"):
                readme.write_text(text, encoding="utf-8")
                self.assertEqual(find_license(module), ("MISSING LICENSE FILE", ""))
            readme.write_text("## License\n\nMIT\n\n## Author\nSomeone\n", encoding="utf-8")
            self.assertEqual(find_license(module), ("MIT", "README.md (declaração explícita)"))
            (module / "LICENSE").write_text("unclassified", encoding="utf-8")
            self.assertEqual(find_license(module), ("UNKNOWN", "LICENSE"))


if __name__ == "__main__":
    unittest.main()
