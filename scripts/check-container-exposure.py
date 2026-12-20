#!/usr/bin/env python3
"""Guard the repository's documented and Compose-published API exposure."""

from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parent.parent
compose = (ROOT / "docker-compose.yml").read_text(encoding="utf-8")
readme = (ROOT / "README.md").read_text(encoding="utf-8")

checks = {
    "Compose publishes only on host loopback": (
        '      - "127.0.0.1:${SVARGA_PORT:-8080}:8080"' in compose
    ),
    "README docker run example publishes only on host loopback": (
        "docker run --rm -p 127.0.0.1:8080:8080 "
        "ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest" in readme
    ),
    "README explicitly warns that the API has no authentication": (
        "no authentication or authorization layer" in readme.lower()
    ),
    "README warns against public or untrusted exposure": (
        "do not publish this api to public or untrusted networks" in readme.lower()
    ),
}

failed = False
for description, passed in checks.items():
    status = "PASS" if passed else "FAIL"
    print(f"{status}: {description}")
    failed |= not passed

if failed:
    sys.exit(1)
