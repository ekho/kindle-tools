import hashlib
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest


class HID(unittest.TestCase):
    def test_version_pins_and_restore(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            script = Path("src/cards.sh").read_text().replace("root=/mnt/us", 'root="$PWD"')
            script = script.replace("    sync", "    :")
            if sys.platform == "darwin":
                script = script.replace("stat -c %h", "stat -f %l")
            for digest, fixture in {
                "ab7ea9cf9d874bfd69ed2f4919393e8c907e6f63cef507673f1613ae09049cd4": "3.21.1",
                "01e792ab6e203cd0b25ba351da5b832f10c043ed7cb38acf1941f2ea48f95646": "mapper-3.21.1",
                "02c5296dbecfd04075d15a60421407dafcc23450da59239c771ac9b747e97649": "MapperManager",
                "e26973564e951410d2044856002836a9e1a7649929c02b613ab8eab501502f79": "3.22.0",
                "0f91086a4702a6f07bf24c3683780fc882c320d23473e2c6892624b6b5f27c49": "mapper-3.22.0",
            }.items():
                script = script.replace(digest, hashlib.sha256(fixture.encode()).hexdigest())
            (root/"cards.sh").write_text(script)
            for folder in ("documents", "kindle_hid_passthrough/illusion", "kindle-button-mapper/illusion"):
                (root/folder).mkdir(parents=True)
            (root/"kindle_hid_passthrough/kindle-hid-passthrough").touch()
            mapper = root/"kindle-button-mapper/kindle-button-mapper"
            db = root/"kmc/kpm/kpm.db"
            db.parent.mkdir(parents=True)
            conn = sqlite3.connect(db, isolation_level=None)
            self.addCleanup(conn.close)
            conn.execute("CREATE TABLE installed_packages(id, version_major, version_minor, version_patch)")

            def set_version(value):
                conn.execute("DELETE FROM installed_packages")
                conn.execute("INSERT INTO installed_packages VALUES ('kindle-hid-passthrough', ?, ?, ?)",
                             value.split("."))

            def run(action):
                return subprocess.check_output(["sh", "cards.sh", action, key], cwd=root, text=True).strip()

            for key, app, name in (("bt", "kindle_hid_passthrough", "BTManager.sh"),
                                   ("mapper", "kindle-button-mapper", "MapperManager.sh")):
                card = root/"documents"/name
                alt = root/app/"illusion"/name
                for release, other in (("3.21.1", "3.22.0"), ("3.22.0", "3.21.1")):
                    with self.subTest(key=key, release=release):
                        original = release if key == "bt" else "MapperManager"
                        card.write_text(original)
                        alt.write_text(original)
                        mapper.write_text("mapper-"+release)
                        set_version(release)
                        self.assertEqual(run("status"), "visible")
                        run("hide")
                        self.assertEqual(run("status"), "hidden")
                        set_version(other)
                        self.assertEqual(run("status"), "corrupt" if key == "bt" else "unknown")
                        with self.assertRaises(subprocess.CalledProcessError):
                            run("show")
                        set_version("3.22.1")
                        self.assertEqual(run("status"), "unknown")
                        set_version(release)
                        run("show")
                        self.assertEqual(card.read_text(), original)
                        self.assertIn(f" {release} ", (root/".kindle-tools-cards"/(name+".log")).read_text())
