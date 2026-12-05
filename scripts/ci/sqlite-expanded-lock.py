"""Check downloaded modules and go.sum against the fixed expanded graph."""
import json
import pathlib
import sys


def read_sums(path):
    rows = {}
    for line in pathlib.Path(path).read_text().splitlines():
        module, version, checksum = line.split()
        key = (module, version)
        if key in rows or not checksum.startswith("h1:"):
            raise SystemExit("invalid or duplicate checksum entry")
        rows[key] = checksum
    return rows


def main():
    expected = read_sums(sys.argv[1])
    if len(expected) != 48:
        raise SystemExit("unexpected expanded lock size")
    raw = pathlib.Path(sys.argv[2]).read_text()
    decoder = json.JSONDecoder()
    downloaded = {}
    while raw.strip():
        item, length = decoder.raw_decode(raw.lstrip())
        raw = raw.lstrip()[length:]
        if item.get("Error"):
            raise SystemExit("download error")
        for suffix, field in (("", "Sum"), ("/go.mod", "GoModSum")):
            key = (item["Path"], item["Version"] + suffix)
            if key in downloaded or not item.get(field):
                raise SystemExit("duplicate or missing downloaded checksum")
            downloaded[key] = item[field]
    actual = read_sums(sys.argv[3])
    for name, rows in (("download", downloaded), ("go.sum", actual)):
        missing = sorted(expected.keys() - rows.keys())
        extra = sorted(rows.keys() - expected.keys())
        changed = sorted(k for k in rows.keys() & expected.keys() if rows[k] != expected[k])
        print("SQLITE_CHECKSUM_DIFF", name, json.dumps(
            {"missing": missing, "extra": extra, "changed": changed}))
        if missing or extra or changed:
            raise SystemExit("locked checksums differ")
    print("SQLITE_EXPANDED_CHECKSUMS_PASS", len(expected))


if __name__ == "__main__":
    main()
