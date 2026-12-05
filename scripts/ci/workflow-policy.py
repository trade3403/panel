"""Narrow policy for the repository's canonical workflow syntax.
Actionlint separately validates YAML and GitHub Actions semantics.
"""
import pathlib
import re
import subprocess


def require(condition, message):
    if not condition:
        raise ValueError(message)


def validate_events(text, name):
    # Intentionally restrict canonical event syntax instead of pretending a
    # line regex can interpret arbitrary YAML. Only these two simple events
    # are in scope; event filters or new triggers require explicit review.
    lines = text.splitlines()
    top = [i for i, line in enumerate(lines) if re.match(r"^on\s*:", line)]
    require(len(top) == 1 and lines[top[0]] == "on:", f"{name}: require canonical on block")
    events = []
    for line in lines[top[0] + 1:]:
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        if not line[0].isspace():
            break
        match = re.fullmatch(r"  (push|pull_request):", line)
        require(match is not None, f"{name}: unexpected event syntax: {line}")
        events.append(match.group(1))
    require(events and len(events) == len(set(events)), f"{name}: missing or repeated event")


def event_regressions():
    for valid in ("on:\n  push:\n", "on:\n  push:\n  pull_request:\n"):
        validate_events(valid, "event regression")
    for invalid in (
        "on: [push, pull_request_target]\n",
        "on: {push: null, workflow_run: null}\n",
        "on:\n  push:\n  'pull_request_target':\n",
        "on:\n  push:\n  workflow_run:\n",
        "on:\n  push:\n  push:\n",
        "on:\n  push:\n    branches: [main]\n",
    ):
        try:
            validate_events(invalid, "event regression")
        except ValueError:
            continue
        raise AssertionError("Unexpected event syntax accepted")


def validate(text, name):
    validate_events(text, name)
    lines = text.splitlines()
    require(
        re.search(r"(?m)^permissions:\n  contents: read$", text),
        f"{name}: require top-level read-only contents permission",
    )
    runners = []
    for line in lines:
        stripped = line.strip()
        if not stripped or stripped.startswith("#"):
            continue
        require(
            not re.fullmatch(r"[^#]+:\s*(write|write-all)\s*(?:#.*)?", stripped),
            f"{name}: write permission forbidden: {stripped}",
        )
        require(
            not re.match(r"(pull_request_target|workflow_run)\s*:", stripped),
            f"{name}: forbidden event: {stripped}",
        )
        if re.match(r"runs-on\s*:", stripped):
            require(
                re.fullmatch(r"runs-on:[ \t]+ubuntu-24\.04", stripped),
                f"{name}: runner must be literal ubuntu-24.04: {stripped}",
            )
            runners.append(stripped)
        if re.match(r"(?:-[ \t]+)?uses\s*:", stripped):
            require(
                re.fullmatch(r"(?:-[ \t]+)?uses:[ \t]+actions/[a-z-]+@[0-9a-f]{40}", stripped),
                f"{name}: action must be official and SHA-pinned: {stripped}",
            )
    require(runners, f"{name}: no canonical runner declarations")
    checkouts = re.findall(r"(?m)^[ \t]*(?:-[ \t]+)?uses: actions/checkout@[0-9a-f]{40}$", text)
    disabled = re.findall(r"(?m)^[ \t]*persist-credentials: false[ \t]*$", text)
    require(len(checkouts) == len(disabled), f"{name}: checkout credential policy")


def main():
    event_regressions()
    files = subprocess.check_output(
        ["git", "ls-files", ".github/workflows"], text=True
    ).splitlines()
    workflows = [file for file in files if file.endswith((".yml", ".yaml"))]
    require(workflows, "No tracked workflows")
    for file in workflows:
        validate(pathlib.Path(file).read_text(), file)
    print("Pinned actions, read-only contents, hosted runner policy passed")


if __name__ == "__main__":
    main()
