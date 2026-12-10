#!/usr/bin/env python3
"""Regression checks for the localization checker itself."""
import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("localization", Path(__file__).with_name("check-localization.py"))
localization = importlib.util.module_from_spec(spec)
spec.loader.exec_module(localization)


class LocalizationChecks(unittest.TestCase):
    def test_placeholders_allow_reordering(self):
        self.assertEqual(localization.placeholders("%s %d {name}"), localization.placeholders("{name} %[2]d %[1]s"))

    def test_placeholders_reject_missing_or_changed_arguments(self):
        for translated in ("%s {name}", "%s %s {name}", "%s %d {other}", "%s %d {name} {name}"):
            self.assertNotEqual(localization.placeholders("%s %d {name}"), localization.placeholders(translated))

    def test_duplicate_keys_are_rejected(self):
        with self.assertRaisesRegex(ValueError, "duplicate"):
            localization.unique_object([("Save", "Mentés"), ("Save", "Másik")])

    def test_raw_copy_is_rejected(self):
        for markup in ('<button>Save</button>', '<input placeholder="Name">', '<button aria-label="Close">×</button>'):
            with self.assertRaisesRegex(ValueError, "untranslated"):
                localization.CopyCheck("test.html").feed(markup)

    def test_configured_copy_does_not_need_catalog_entries(self):
        config = {"apps": [{"name": "A new app", "description": "Any operator copy", "translations": {
            "hu": {"name": "Új alkalmazás", "description": "Tetszőleges szöveg"},
            "de": {"name": "Neue App", "description": "Beliebiger Text"},
        }}]}
        localization.check_cards("test.json", config, {"hu"})

    def test_configured_languages_cover_every_card(self):
        config = {"apps": [
            {"name": "First", "translations": {"hu": {"name": "Első"}, "de": {"name": "Erste"}}},
            {"name": "Second", "translations": {"hu": {"name": "Második"}}},
        ]}
        with self.assertRaisesRegex(ValueError, "de translation missing"):
            localization.check_cards("test.json", config, {"hu"})

    def test_missing_configured_translation_is_rejected(self):
        config = {"apps": [{"name": "Sign in"}]}
        with self.assertRaisesRegex(ValueError, "hu translation missing"):
            localization.check_cards("test.json", config, {"hu"})

    def test_catalogs_can_have_separate_backend_and_browser_keys(self):
        localization.check_catalogs("backend", {"hu": {"Signed-in account": "Bejelentkezett fiók"}})
        localization.check_catalogs("browser", {"en": {}, "hu": {"Done.": "Kész."}})

    def test_browser_catalog_placeholders_are_checked(self):
        with self.assertRaisesRegex(ValueError, "mismatched placeholders"):
            localization.check_catalogs("browser", {"en": {}, "hu": {"Hello {name}": "Szia"}})

    def test_brand_and_symbols_are_allowed(self):
        localization.CopyCheck("test.html").feed('<p>Razzie Cloud · GitHub</p><button>×</button><span>123</span>')


if __name__ == "__main__":
    unittest.main()
