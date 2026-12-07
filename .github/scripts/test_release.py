import json
import unittest

from publish_release import release_notes
from release_metadata import PLUGIN_ID, read_metadata, verify_ldflags


class ReleaseMetadataTests(unittest.TestCase):
    def test_descriptor_identity_and_version(self):
        version, raw = read_metadata()
        descriptor = json.loads(raw)
        self.assertEqual(descriptor["plugin_id"], PLUGIN_ID)
        self.assertEqual(descriptor["plugin_version"], version)
        self.assertRegex(version, r"^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$")
        self.assertEqual(set(descriptor["i18n"]["description"]), {"zh", "en", "zh-Hant", "ms"})

    def test_linker_flags_must_match_descriptor(self):
        version, _ = read_metadata()
        verify_ldflags(f"-s -w -X main.pluginVersion={version}", version)
        with self.assertRaises(ValueError):
            verify_ldflags("-s -w -X main.pluginVersion=9.9.9", version)

    def test_release_notes_match_descriptor_version(self):
        version, _ = read_metadata()
        notes = release_notes(version)
        self.assertIn("### Added", notes)
        self.assertIn("### Changed", notes)
        self.assertIn("### Compatibility", notes)
        self.assertNotIn(f"[{version}]:", notes)

    def test_release_notes_reject_missing_version(self):
        with self.assertRaises(ValueError):
            release_notes("9.9.9")


if __name__ == "__main__":
    unittest.main()
