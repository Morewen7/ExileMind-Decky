"""Build a Decky installation archive from a clean checkout."""

import json
import os
from pathlib import Path
import subprocess
import zipfile

os.chdir(Path(__file__).resolve().parent)
version = json.loads(Path("package.json").read_text())["version"]
subprocess.run(["npm", "run", "build"], check=True)
Path("bin").mkdir(exist_ok=True)
subprocess.run(
    ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", "bin/hud", "./hud"],
    env=dict(os.environ, GOOS="linux", GOARCH="amd64", CGO_ENABLED="0"),
    check=True,
)
Path("build").mkdir(exist_ok=True)
target = Path("build") / f"ExileMind-Decky-{version}.zip"
with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as archive:
    for item in [
        "main.py",
        "package.json",
        "plugin.json",
        "dist/index.js",
        "bin/hud",
        *sorted(Path("licenses").glob("*")),
    ]:
        archive.write(item, "ExileMind/" + str(item))
print(target)
