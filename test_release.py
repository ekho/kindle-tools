import json
import subprocess
import tarfile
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
            # Existing devices compare the launcher byte for byte during upgrade.
            with tarfile.open("kindle-tools_0.8.2_kindlehf.kpkg") as old:
                self.assertEqual(tar.extractfile("KindleTools.sh").read(), old.extractfile("KindleTools.sh").read())
        for script in build.src.glob("*.sh"):
            subprocess.run(["sh", "-n", script], check=True)
