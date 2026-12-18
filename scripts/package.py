"""生成市场、独立归档及校验和。只复制示例声明的交付文件。"""
import hashlib
import json
import shutil
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
market = root / "marketplace"
dist = root / "dist"
catalog = {"schemaVersion": "mogick.marketplace.v1", "name": "simulation-lab",
           "owner": {"name": "Mogick 示例"}, "plugins": []}
hashes = []
for folder in sorted((root / "examples").glob("0?-*")):
    manifest = json.loads((folder / "plugin.json").read_text(encoding="utf-8"))
    name = manifest["name"]
    if name != folder.name[3:] or not name.isascii():
        raise ValueError(folder)
    if name in {"simulation-data-analyzer", "simulation-data-analyzer-mogick", "simulation-report"} and not (folder / "bin/simulation-analyzer.exe").is_file():
        raise FileNotFoundError("缺少 Windows x64 程序，请先构建")
    target = market / "plugins" / name
    archive = dist / (name + ".zip")
    with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as out:
        for path in sorted(folder.rglob("*")):
            if path.is_symlink() or path.is_junction():
                raise ValueError(path)
            if not path.is_file() or path.suffix not in {".md", ".exe", ".json", ".csv", ".mo"}:
                continue
            rel = path.relative_to(folder)
            dest = target / rel
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(path, dest)
            out.write(path, rel.as_posix())
    hashes.append(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}")
    catalog["plugins"].append(dict(name=name, source="./plugins/" + name,
                                   description=manifest["description"]))
if len(hashes) != 8:
    raise ValueError("需要八个插件")
(market / "marketplace.json").write_text(json.dumps(catalog, ensure_ascii=False, indent=2), encoding="utf-8")
(dist / "SHA256SUMS.txt").write_text("\n".join(hashes) + "\n", encoding="utf-8")
