#!/usr/bin/env python3
"""Check catalog integrity, deployed Landing cards and untranslated template copy."""
import collections
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
APPS = tuple(sorted(p.name for p in (ROOT / "services").iterdir() if
                    (p / "internal/web/templates.html").is_file() or
                    (p / "go.mod").is_file() and (p / "index.html").is_file()))
# Product/protocol names and example storage keys retain their source spelling.
MACHINE_COPY = {
    "UTC", "UUID", "FEN", "PGN", "Markdown", "Amazon S3", "Backblaze B2 (S3 API)",
    "Amazon S3Backblaze B2", "base32", "base32768", "base64", "rclone crypt",
    ".md", ".mmd", ".svg", "documents/personal", "eu-central-003", "example.txt",
    "https://s3.example.com", "new-folder", "my-notes", "notes/example.md",
    "personal/", "256 KiB / 5,000", "breadcrumb",
}


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate translation key: {key!r}")
        result[key] = value
    return result


def read_json(path):
    return json.loads(path.read_text(), object_pairs_hook=unique_object)


def placeholders(text):
    result = collections.Counter(re.findall(r"\{[a-zA-Z]\w*\}", text))
    position = 1
    for match in re.finditer(r"%(?:\[(\d+)\])?[-+#0 ]*(?:\d+)?(?:\.\d+)?([a-zA-Z%])", text):
        if match[2] == "%":
            continue
        index = int(match[1]) if match[1] else position
        result[f"%{index}:{match[2]}"] += 1
        position = index + 1
    return result


class CopyCheck(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.path = path

    def check(self, text):
        # Product names and source identifiers retain their spelling.
        text = text.strip()
        if text in MACHINE_COPY:
            return
        text = text.replace("Razzie Cloud", "").replace("GitHub", "")
        if any(char.isalpha() for char in text):
            raise ValueError(f"{self.path}: untranslated template copy: {text!r}")

    def handle_data(self, data):
        self.check(data)

    def handle_starttag(self, tag, attrs):
        for name, value in attrs:
            if name in ("aria-label", "title", "placeholder", "alt", "data-tooltip") and value:
                self.check(value)


def check_cards(name, config, languages):
    # Configured content is translated by record, never by matching a UI catalog key.
    languages = set(languages)
    for card in config["apps"]:
        languages.update(card.get("translations", {}))
    for card in config["apps"]:
        for tag in languages - {"en"}:
            translated = card.get("translations", {}).get(tag, {})
            for field in ("name", "description"):
                value = translated.get(field)
                if card.get(field) and (not isinstance(value, str) or not value.strip()):
                    raise ValueError(f"{name}: {tag} translation missing for {card[field]!r}")


def check_catalogs(name, messages):
    if "hu" not in messages:
        raise ValueError(f"{name}: Hungarian catalog missing")
    for tag, catalog in messages.items():
        if tag == "en" and not catalog:
            continue  # English source messages need no dictionary entries.
        if catalog.keys() != messages["hu"].keys():
            raise ValueError(f"{name}/{tag}: language catalogs have different source keys")
        for source, translated in catalog.items():
            if not source.strip() or not isinstance(translated, str) or not translated.strip():
                raise ValueError(f"{name}/{tag}: empty translation for {source!r}")
            if placeholders(source) != placeholders(translated):
                raise ValueError(f"{name}/{tag}: mismatched placeholders for {source!r}")


def check():
    catalogs = {}
    for app in APPS:
        folder = ROOT / "services" / app / ("internal/locale" if (ROOT / "services" / app / "internal/locale").is_dir() else "internal/web/locale")
        messages = {p.stem: read_json(p) for p in folder.glob("*.json")}
        check_catalogs(app, messages)
        browser_folder = ROOT / "services" / app / "internal/web/static"
        browser = {tag: read_json(browser_folder / f"{tag}.json")
                   for tag in {"en", *messages} if (browser_folder / f"{tag}.json").is_file()}
        if browser:
            missing = {"en", *messages} - browser.keys()
            if missing:
                raise ValueError(f"{app}: browser catalogs missing for {sorted(missing)}")
            check_catalogs(f"{app}/browser", browser)
        catalogs[app] = messages
    for name in ("services/landing/apps.example.json", "infra/landing-apps.json"):
        check_cards(name, read_json(ROOT / name), catalogs["landing"].keys())
    templates = [ROOT / "services/landing/index.html"]
    templates.extend(ROOT / "services" / app / "internal/web/templates.html" for app in APPS if app != "landing")
    for path in templates:
        parser = CopyCheck(str(path.relative_to(ROOT)))
        source = path.read_text()
        # Notes has one attribute-only template, which contains no displayed copy.
        source = re.sub(r'{{define "panel-navigation"}}.*?{{end}}', "", source, flags=re.S)
        parser.feed(re.sub(r"{{.*?}}", "", source, flags=re.S))
    print(f"Localization checks passed for {len(APPS)} apps and all configured Landing cards.")


if __name__ == "__main__":
    try:
        check()
    except (ValueError, OSError) as error:
        sys.exit(str(error))
