import unittest

from check_upstream_catalog import compare_models, parse_upstream_models


UPSTREAM = '''
var modelDefs = []modelDef{
    {"flash", "标准", "desc", true, true},
    {"pro", "高级", "desc", false, true},
}
'''


class UpstreamCatalogTests(unittest.TestCase):
    def test_parse_upstream_models(self):
        self.assertEqual(
            parse_upstream_models(UPSTREAM),
            [
                {"id": "flash", "name": "标准", "vision": True},
                {"id": "pro", "name": "高级", "vision": False},
            ],
        )

    def test_parse_rejects_unrecognized_format(self):
        with self.assertRaises(ValueError):
            parse_upstream_models("var modelDefs = []modelDef{ {\"flash\"} }")

    def test_compare_models_reports_drift(self):
        local = [{"id": "flash", "name": "标准", "vision": True}]
        upstream = [
            {"id": "flash", "name": "标准", "vision": True},
            {"id": "pro", "name": "高级", "vision": False},
        ]
        self.assertEqual(compare_models(local, upstream), ["added upstream: pro"])


if __name__ == "__main__":
    unittest.main()
