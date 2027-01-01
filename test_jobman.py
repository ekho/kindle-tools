import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import unittest


class Jobman(unittest.TestCase):
    def test_hidden_launcher(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            for folder in ("documents", "jobman"):
                (root/folder).mkdir()
            script = Path("src/cards.sh").read_text().replace("root=/mnt/us", 'root="$PWD"')
            script = script.replace("    sync", "    :")
            if sys.platform == "darwin":
                script = script.replace("stat -c %h", "stat -f %l")
            card = root/"documents/jobman.sh"
            binary = root/"jobman/jobman"
            marker = root/"jobman/JOBMAN_INSTALLED"
            saved = root/".kindle-tools-cards/jobman.sh.original"
            card.write_text('echo "$1" > "$PWD/result"\n')
            binary.write_text("test binary")
            binary.chmod(0o700)
            original = card.read_bytes()
            # Pin the disposable fixture instead of shipping Jobman.
            start = script.index("        jobman)")
            digests = iter(hashlib.sha256(f.read_bytes()).hexdigest() for f in (card, binary))
            script = script[:start] + re.sub(r"hash=[0-9a-f]{64}", lambda m: "hash="+next(digests),
                                             script[start:], count=2)
            (root/"cards.sh").write_text(script)
            for name, body in {"sqlite3": "cat version", "setsid": 'exec "$@"'}.items():
                (root/name).write_text("#!/bin/sh\n"+body+"\n")
                (root/name).chmod(0o700)
            version = root/"version"
            version.write_text("1.3.1")

            def command(action, ok=True):
                result = subprocess.run(["sh", "cards.sh", action, "jobman"], cwd=root,
                                        env=dict(os.environ, PATH=f"{root}:{os.environ['PATH']}"),
                                        text=True, capture_output=True, timeout=5)
                self.assertEqual(result.returncode == 0, ok, (action, result.stderr))
                return result.stdout.strip()

            command("hide", False)
            marker.touch()
            self.assertEqual(command("status"), "visible")
            command("hide")
            self.assertFalse(card.exists())
            self.assertEqual(command("status"), "hidden")
            (root/"installed").mkdir()
            uninstall = Path("src/uninstall.sh").read_text().replace("/mnt/us/documents", '"$PWD/documents"')
            subprocess.run(["sh", "-c", uninstall, "uninstall.sh", "upgrade"], cwd=root,
                           env=dict(os.environ, PATH=f"{root}:{os.environ['PATH']}"), check=True)
            self.assertEqual(command("status"), "hidden")
            command("available")
            command("launch")
            for _ in range(100):
                if (root/"result").exists() and (root/"result").read_text().strip():
                    break
                time.sleep(.01)
            self.assertEqual((root/"result").read_text().strip(), "--detached")
            version.write_text("1.3.2")
            command("launch", False)
            command("show", False)
            version.write_text("1.3.1")
            saved.write_bytes(b"changed")
            command("launch", False)
            saved.write_bytes(original)
            marker.unlink()
            command("available", False)
            command("restore-all")
            self.assertEqual(card.read_bytes(), original)
            self.assertFalse(saved.exists())
