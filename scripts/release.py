"""从已验证的独立插件包生成 Windows x64 本地市场，避免混入旧文件。"""
import hashlib
import json
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
dist = root / "dist"
output = dist / "release"
output.mkdir(exist_ok=True)
if any(output.iterdir()):
    raise SystemExit("请使用空的 dist/release 目录，避免混入旧版本。")
catalog = root / "marketplace/marketplace.json"
plugins = json.loads(catalog.read_text(encoding="utf-8"))["plugins"]
bundle = output / "mogick-examples-windows-x64.zip"
with zipfile.ZipFile(bundle, "w", zipfile.ZIP_DEFLATED) as market:
    market.write(root / "RELEASE.md", "README.md")
    market.write(catalog, "marketplace/marketplace.json")
    market.write(dist / "material-server.exe", "dist/material-server.exe")
    for plugin in plugins:
        name = plugin["name"]
        archive = output / f"{name}.zip"
        archive.write_bytes((dist / archive.name).read_bytes())
        with zipfile.ZipFile(archive) as source:
            for item in source.namelist():
                market.writestr(f"marketplace/plugins/{name}/{item}", source.read(item))

checksums = []
for path in sorted(output.glob("*.zip")):
    with zipfile.ZipFile(path) as archive:
        if archive.testzip() is not None:
            raise ValueError(path)
    checksums.append(f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}")
(output / "SHA256SUMS.txt").write_text("\n".join(checksums) + "\n", encoding="utf-8")
