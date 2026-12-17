"""Package tracked files only, plus explicit products from the build jobs."""
from pathlib import Path
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED
import subprocess
import hashlib

root = Path(__file__).resolve().parents[1]
dist = root / "dist"
files = subprocess.check_output(["git", "ls-files", "-z"], cwd=root).decode().split("\0")[:-1]
archives = []


def package(name, subset, extras=()):
    path = dist / f"Trash-Panda-{name}.zip"
    inputs = [(file, root / file) for file in subset]
    inputs.extend((file, dist / file) for file in extras)
    with ZipFile(path, "w") as archive:
        for name, source in sorted(inputs):
            if source.is_symlink() or not source.is_file():
                raise ValueError(source)
            item = ZipInfo(name)
            item.external_attr = 0o100644 << 16
            archive.writestr(item, source.read_bytes(), ZIP_DEFLATED, compresslevel=5)
    with ZipFile(path) as archive:
        for name, source in inputs:
            if archive.read(name) != source.read_bytes():
                raise ValueError(name)
    archives.append(path)


if __name__ == "__main__":
    package("Windows-x64", [x for x in files if x.startswith("docs/") or x.endswith(".md")
            or x in ("LICENSE", "THIRD_PARTY.txt", "tools/Test-Windows.ps1")],
            ["TrashPanda.exe", "Pair.exe"])
    package("source", files)
    package("Expo", [x for x in files if x.startswith("mobile/") and not x.endswith((".go", "/turn.png"))]
            + ["LICENSE", "docs/protocol.md", "docs/devices.md"])
    package("ESP32-S3", [x for x in files if x.startswith("firmware/")]
            + ["docs/protocol.md", "docs/devices.md", "docs/hardware.md", "LICENSE"], ["pip.tpa"])
    with (dist / "SHA256SUMS.txt").open("w", newline="\n") as checks:
        for path in sorted(archives):
            print(hashlib.sha256(path.read_bytes()).hexdigest(), path.name, sep="  ", file=checks)
