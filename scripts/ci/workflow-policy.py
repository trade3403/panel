"""Narrow repository CI policy; actionlint validates actual workflow syntax."""
import pathlib
import re
import subprocess

files = subprocess.check_output(["git", "ls-files", ".github/workflows"], text=True).splitlines()
assert files, "No tracked workflows"
for file in files:
    if not file.endswith((".yml", ".yaml")):
        continue
    text = pathlib.Path(file).read_text()
    assert re.search(r"(?m)^permissions:\n  contents: read$", text), file
    assert not re.search(r"(?m)^\s*[^#\n]+:\s*(write|write-all)\s*(?:#.*)?$", text), file
    assert not re.search(r"(?m)^\s*pull_request_target\s*:", text), file
    assert not re.search(r"(?m)^\s*workflow_run\s*:", text), file
    assert not re.search(r"(?m)^\s*runs-on:\s*(?!ubuntu-24\.04\s*$).+", text), file
    for line in text.splitlines():
        match = re.match(r"^\s*(?:-\s*)?uses:\s*(\S+)\s*$", line)
        if match:
            assert re.fullmatch(r"actions/[a-z-]+@[0-9a-f]{40}", match[1]), line
        if re.match(r"^\s*(?:-\s*)?uses:\s*actions/checkout@", line):
            # The current workflow has explicit persist-credentials per checkout.
            pos = text.splitlines().index(line)
    assert len(re.findall(r"(?m)^\s*(?:-\s*)?uses: actions/checkout@", text)) == len(re.findall(r"(?m)^\s*persist-credentials: false\s*$", text)), file
print("Pinned actions, read-only contents, hosted runner policy passed")
