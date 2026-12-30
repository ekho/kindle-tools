import base64
import json
from pathlib import Path
import subprocess
import tarfile
import tempfile
import unittest

import build
from version import next_version


class Release(unittest.TestCase):
    def test_commits(self):
        for messages, expected in [
            ([], "0.8.2"),
            (["docs: update", "ci: run", "Merge pull request #1", "other"], "0.8.2"),
            (["fix(cards): restore", "perf: reduce size"], "0.8.3"),
            (["fix: bug", "feat(menu): status", "docs: update"], "0.9.0"),
            (["feat: menu", "refactor(api)!: remove"], "1.0.0"),
            (["chore: change\n\nBREAKING CHANGE: new format"], "1.0.0"),
            (["fix: change\n\nBREAKING-CHANGE: new format"], "1.0.0"),
        ]:
            with self.subTest(messages=messages):
                self.assertEqual(next_version("0.8.2", messages), expected)

    def test_package(self):
        repo = json.loads((build.out.parent/"repo.json").read_text())
        self.assertEqual(repo["id"], "kindle-tools-local")
        artifact, = repo["packages"]["kindle-tools"]["artifacts"]
        self.assertEqual(artifact["url"], build.out.name)
        self.assertEqual(build.package(), build.out.read_bytes())
        with tarfile.open(build.out) as tar:
            self.assertEqual(tar.getnames(), sorted(build.files))
            package = json.load(tar.extractfile("manifest.json"))
            for key in ("version", "dependencies", "supported_platforms"):
                self.assertEqual(package[key], artifact[key])
            self.assertEqual(".".join(map(str, package["version"])), build.version)
            self.assertEqual(tar.extractfile("menu").read(20)[18:], b"\x28\x00")
            launcher = tar.extractfile("KindleTools.sh").read()
            icon = base64.b64decode(launcher.split(b"base64,", 1)[1].splitlines()[0], validate=True)
            self.assertEqual(icon[:8], b"\x89PNG\r\n\x1a\n")
            self.assertEqual(icon[16:24], (477).to_bytes(4, "big") + (729).to_bytes(4, "big"))
        for script in build.src.glob("*.sh"):
            subprocess.run(["sh", "-n", script], check=True)

    def test_cover_upgrade(self):
        with tarfile.open("kindle-tools_0.8.2_kindlehf.kpkg") as old:
            previous = old.extractfile("KindleTools.sh").read()
        current = (build.src/"KindleTools.sh").read_bytes()
        self.assertNotEqual(previous, current)
        self.assertEqual(previous.splitlines()[4:], current.splitlines()[4:])
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root/"documents").mkdir()
            (root/"KindleTools.sh").write_bytes(current)
            script = (build.src/"install.sh").read_text().replace("/mnt/us/documents", '"$PWD/documents"')
            (root/"install.sh").write_text(script)
            card = root/"documents/KindleTools.sh"
            for original, args, allowed in [
                (previous, [], False), (previous + b"# custom\n", ["upgrade"], False),
                (previous, ["upgrade"], True), (current, ["upgrade"], True),
            ]:
                card.write_bytes(original)
                result = subprocess.run(["sh", "install.sh", *args], cwd=root)
                self.assertEqual(result.returncode == 0, allowed)
                self.assertEqual(card.read_bytes(), current if allowed else original)
