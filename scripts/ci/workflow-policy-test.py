"""Regression tests for the exact runner-label false positive."""
import importlib.util
import pathlib
import unittest

spec = importlib.util.spec_from_file_location(
    "workflow_policy", pathlib.Path(__file__).with_name("workflow-policy.py")
)
policy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(policy)

BASE = """name: Example
on:
  push:
permissions:
  contents: read
jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@0123456789012345678901234567890123456789
        with:
          persist-credentials: false
"""


class WorkflowPolicyTest(unittest.TestCase):
    def test_literal_runner_is_accepted(self):
        policy.validate(BASE, "valid")
        policy.validate(BASE.replace("runs-on: ", "runs-on:    "), "valid-spaces")

    def test_disallowed_runners(self):
        for runner in ("self-hosted", "ubuntu-latest", "[self-hosted, Linux]", "${{ matrix.os }}", "ubuntu-24.04-extra", ""):
            with self.subTest(runner=runner), self.assertRaises(ValueError):
                policy.validate(BASE.replace("runs-on: ubuntu-24.04", "runs-on: " + runner), "bad")

    def test_forbidden_event_permission_and_action(self):
        for source in (
            BASE.replace("push:", "pull_request_target:"),
            BASE.replace("push:", "workflow_run:"),
            BASE.replace("contents: read", "contents: write"),
            BASE.replace("0123456789012345678901234567890123456789", "v4"),
            BASE.replace("persist-credentials: false", "persist-credentials: true"),
        ):
            with self.subTest(source=source), self.assertRaises(ValueError):
                policy.validate(source, "bad")


if __name__ == "__main__":
    unittest.main()
