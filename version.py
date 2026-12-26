"""Compute a stable release version from reachable tags and Conventional Commits."""
import re
import subprocess


def bump(message):
    header, _, body = message.partition("\n")
    match = re.fullmatch(r"([a-zA-Z]+)(?:\([^)]+\))?(!?): .+", header)
    if not match:
        return 0
    if match[2] or re.search(r"^BREAKING[ -]CHANGE: .+", body, re.M):
        return 3
    return {"feat": 2, "fix": 1, "perf": 1, "revert": 1}.get(match[1].lower(), 0)


def next_version(base, messages):
    change = max(map(bump, messages), default=0)
    if not change:
        return base
    numbers = list(map(int, base.split(".")))
    index = 3 - change
    numbers[index] += 1
    numbers[index+1:] = [0] * (change-1)
    return ".".join(map(str, numbers))


def git(*args):
    return subprocess.check_output(["git", *args], text=True).rstrip("\n")


if __name__ == "__main__":
    tags = git("tag", "--merged", "HEAD", "--sort=-version:refname").splitlines()
    tag = next(t for t in tags if re.fullmatch(r"v(?:0|[1-9]\d*)(?:\.(?:0|[1-9]\d*)){2}", t))
    messages = git("log", "-z", "--format=%B", tag+"..HEAD").split("\0")
    version = next_version(tag[1:], messages)
    print(version)
