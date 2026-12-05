"""Inventory downloaded module bytes, without importing or executing modules."""
import hashlib
import json
import pathlib
import re
import shutil
import sys

CANDIDATE = "github.com/ncruces/go-sqlite3"
VERSION = "v0.38.1"
UPSTREAM_MOD_BLOB = "f554ddbc473279ca96261a8cf4211918912a7b2c"
UPSTREAM_LICENSE_BLOB = "9bdc1df48172422f48100683c16684e071095d3c"
MAX_FILE = 2 * 1024 * 1024
MAX_TOTAL = 32 * 1024 * 1024


def stream(path):
    data = path.read_text()
    decoder = json.JSONDecoder()
    pos = 0
    while pos < len(data):
        while pos < len(data) and data[pos].isspace():
            pos += 1
        if pos == len(data):
            break
        item, pos = decoder.raw_decode(data, pos)
        yield item


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def blob_hash(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def notice_name(name):
    upper = name.upper()
    return bool(re.match(r"^(LICENSE|LICENCE|COPYING|NOTICE|COPYRIGHT|PATENTS|UNLICENSE)([._-].*|$)", upper))


def main():
    evidence = pathlib.Path(sys.argv[1]).resolve()
    cache = pathlib.Path(sys.argv[2]).resolve()
    downloads = list(stream(evidence / "download.json"))
    modules = list(stream(evidence / "modules.json"))
    selected = {(m["Path"], m["Version"]) for m in modules if not m.get("Main")}
    require(selected, "empty module graph")
    require(all(not m.get("Replace") for m in modules), "unexpected replacement")
    seen = set()
    records = []
    total = 0
    candidate_seen = False
    for item in sorted(downloads, key=lambda m: (m["Path"], m["Version"])):
        identity = (item["Path"], item["Version"])
        require(not item.get("Error"), "module download error")
        require(identity not in seen, "duplicate module")
        seen.add(identity)
        require(item.get("Sum", "").startswith("h1:") and item.get("GoModSum", "").startswith("h1:"),
                "missing module checksum")
        directory = pathlib.Path(item["Dir"]).resolve()
        require(directory.is_relative_to(cache), "module outside isolated cache")
        mod = pathlib.Path(item["GoMod"]).resolve()
        require(mod.is_relative_to(cache), "go.mod outside isolated cache")
        mod_bytes = mod.read_bytes()
        if identity == (CANDIDATE, VERSION):
            require(blob_hash(mod_bytes) == UPSTREAM_MOD_BLOB, "candidate go.mod differs from inspected tag")
            require(blob_hash((directory / "LICENSE").read_bytes()) == UPSTREAM_LICENSE_BLOB,
                    "candidate license differs from inspected tag")
            candidate_seen = True
        index = len(records)
        output = evidence / "notices" / str(index)
        files = []
        for file in sorted(directory.rglob("*")):
            if not file.is_file() or not notice_name(file.name):
                continue
            require(not file.is_symlink() and file.resolve().is_relative_to(directory), "unsafe notice path")
            size = file.stat().st_size
            total += size
            require(size <= MAX_FILE and total <= MAX_TOTAL, "notice inventory size limit")
            relative = file.relative_to(directory)
            dest = output / relative
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(file, dest)
            files.append({"path": relative.as_posix(), "bytes": size, "sha256": digest(file.read_bytes()),
                          "archive_path": dest.relative_to(evidence).as_posix()})
        records.append({"path": identity[0], "version": identity[1], "sum": item["Sum"],
                        "go_mod_sum": item["GoModSum"], "go_mod_sha256": digest(mod_bytes),
                        "go_mod_git_blob": blob_hash(mod_bytes), "selected": identity in selected,
                        "notices": files, "has_root_notice": any("/" not in f["path"] for f in files)})
    require(candidate_seen, "pinned candidate not found")
    require(selected <= seen, "selected module without full downloaded source")
    missing = [r["path"] + "@" + r["version"] for r in records if r["selected"] and not r["has_root_notice"]]
    report = {"candidate": CANDIDATE + "@" + VERSION, "selected_modules": len(selected),
              "downloaded_modules": len(records), "notice_bytes": total,
              "missing_root_notice": missing, "modules": records,
              "verdict": "INVENTORY_ONLY_NOT_LICENSE_OR_RUNTIME_APPROVAL"}
    (evidence / "inventory.json").write_text(json.dumps(report, indent=2) + "\n")
    print("SQLITE_DRIVER_INVENTORY", json.dumps({k: v for k, v in report.items() if k != "modules"}))
    require(not missing, "selected module missing root notice; review required")


if __name__ == "__main__":
    main()
