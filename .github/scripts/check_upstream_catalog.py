#!/usr/bin/env python3
"""Compare the embedded QwenWork catalog snapshot with its upstream source."""
import json
import re
import sys
from argparse import ArgumentParser
from pathlib import Path
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[2]
CATALOG_PATH = ROOT / "go" / "catalog.json"
MODEL_BLOCK = re.compile(r"var\s+modelDefs\s*=\s*\[\]modelDef\s*\{(.*?)\n\}", re.DOTALL)
MODEL_ROW = re.compile(
    r'\{\s*"([^"]+)"\s*,\s*"([^"]+)"\s*,\s*"([^"]*)"\s*,\s*(true|false)\s*,\s*(true|false)\s*\}'
)


def parse_upstream_models(source):
    block = MODEL_BLOCK.search(source)
    if block is None:
        raise ValueError("upstream modelDefs block was not found")
    rows = list(MODEL_ROW.finditer(block.group(1)))
    if not rows or len(rows) != block.group(1).count("{"):
        raise ValueError("upstream modelDefs format changed; update the catalog checker")
    return [
        {"id": match.group(1), "name": match.group(2), "vision": match.group(4) == "true"}
        for match in rows
    ]


def normalized(models):
    return {model["id"]: (model["name"], model["vision"]) for model in models}


def compare_models(local_models, upstream_models):
    local = normalized(local_models)
    upstream = normalized(upstream_models)
    changes = []
    for model_id in sorted(local.keys() | upstream.keys()):
        if model_id not in local:
            changes.append(f"added upstream: {model_id}")
        elif model_id not in upstream:
            changes.append(f"removed upstream: {model_id}")
        elif local[model_id] != upstream[model_id]:
            changes.append(f"changed upstream: {model_id} {local[model_id]} -> {upstream[model_id]}")
    return changes


def fetch_upstream(repository, path, ref):
    url = f"https://raw.githubusercontent.com/{repository}/{ref}/{path}"
    request = Request(url, headers={"User-Agent": "omc-qwenwork-alias-router-catalog-check"})
    with urlopen(request, timeout=20) as response:
        return response.read().decode("utf-8")


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("--ref", help="upstream ref; defaults to the pinned snapshot ref")
    args = parser.parse_args()

    catalog = json.loads(CATALOG_PATH.read_text(encoding="utf-8"))
    source = catalog["source"]
    repository = source["repository"].removeprefix("https://github.com/")
    ref = args.ref or source["ref"]
    upstream_source = fetch_upstream(repository, source["path"], ref)
    upstream_models = parse_upstream_models(upstream_source)
    changes = compare_models(catalog["models"], upstream_models)
    if changes:
        print("QwenWork upstream catalog differs from go/catalog.json:", file=sys.stderr)
        for change in changes:
            print(f"  {change}", file=sys.stderr)
        print("Update the snapshot and its source metadata, then run the tests.", file=sys.stderr)
        return 1
    print(f"QwenWork catalog matches {repository}@{ref}: {len(upstream_models)} models")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
