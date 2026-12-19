"""验证实际交付的 ZIP、stdio 和 HTTP 调用，避免仅凭安装状态判定成功。"""
import hashlib
import json
import subprocess
import time
import urllib.request
import zipfile
from pathlib import Path
from tempfile import TemporaryDirectory

root = Path(__file__).resolve().parents[1]
dist = root / "dist"
catalog = json.loads((root / "marketplace/marketplace.json").read_text(encoding="utf-8"))
assert len(catalog["plugins"]) == 8
for line in (dist / "SHA256SUMS.txt").read_text().splitlines():
    digest, name = line.split()
    assert hashlib.sha256((dist / name).read_bytes()).hexdigest() == digest
# 两种包格式必须引用相同的示例资源，独立的安装标识便于切换验证。
for original in ("deepwiki", "simulation-data-analyzer", "modelica-model-review"):
    with zipfile.ZipFile(dist / (original+".zip")) as a, zipfile.ZipFile(dist / (original+"-mogick.zip")) as b:
        assert "$schema" in json.loads(a.read("plugin.json"))
        manifest = json.loads(b.read("plugin.json"))
        assert manifest["schemaVersion"] == "mogick.plugin.v2"
        if original.startswith("modelica"):
            assert a.read("skills/modelica-model-review/SKILL.md") == b.read(manifest["skills"][0][2:]+"/SKILL.md")
        else:
            assert json.loads(a.read("mcp.json"))["mcpServers"][original] == json.loads(b.read(manifest["mcp"][2:]))["mcpServers"][manifest["name"]]
for entry in catalog["plugins"]:
    folder = root / "marketplace" / entry["source"]
    with zipfile.ZipFile(dist / (entry["name"] + ".zip")) as z:
        assert "plugin.json" in z.namelist()
        assert set(z.namelist()) == {p.relative_to(folder).as_posix()
                                     for p in folder.rglob("*") if p.is_file()}
        for name in z.namelist():
            assert z.read(name) == (folder / name).read_bytes()


def exercise(send):
    def call(i, method, **params):
        msg = dict(jsonrpc="2.0", method=method, params=params)
        if i:
            msg["id"] = i
        reply = send(json.dumps(msg).encode())
        if i:
            response = json.loads(reply)
            assert response["id"] == i and "error" not in response, response
            return response["result"]

    info = call(1, "initialize", protocolVersion="2025-06-18", capabilities={},
                clientInfo=dict(name="check", version="1"))
    call(None, "notifications/initialized")
    tools = {t["name"] for t in call(2, "tools/list")["tools"]}

    def run(name, fail=False, **args):
        result = call(3, "tools/call", name=name, arguments=args)
        assert bool(result.get("isError")) == fail, result
        if not fail:
            return result["structuredContent"]
    if mode == "materials":
        assert tools == {"search_material", "list_material_categories", "get_material_properties"}
        assert len(run("list_material_categories")["categories"]) == 2
        assert run("search_material", query="6061")["matches"][0]["id"] == "6061-T6"
        assert run("get_material_properties", id="304-annealed")["material"]["density_kg_m3"] == 8000
        run("get_material_properties", True, id="unknown")
    elif mode == "simulation-report":
        assert tools == {"compare_responses"}
        args = dict(baseline="baseline.csv", optimized="optimized.csv", variable="rpm", target=1000)
        result = run("compare_responses", **args)
        for key, expected in [("baseline", (12.5, .82, 2.30)), ("optimized", (4.8, .65, 1.45))]:
            for field, value in zip(["overshoot_pct", "rise_s", "settling_s"], expected):
                assert abs(result[key][field]-value) < 1e-9, result
        run("compare_responses", True, **dict(args, target=0))
    else:
        args = dict(file="simulation.csv", variable="rpm")
        assert run("list_variables", file=args["file"])["variables"] == ["rpm", "temperature_C"]
        st = run("calculate_statistics", **args)
        assert st["mean"] == 760 and abs(st["rms"]-871.77979)<.001, st
        assert run("find_extrema", **args)["maximum"] == {"time_s": 2, "value": 1200}
        assert len(run("extract_interval", **args, start=1, end=3)["points"]) == 3
        run("calculate_statistics", True, file="../simulation.csv", variable="rpm")
        run("calculate_statistics", True, file="simulation.csv", variable="missing")


for mode in ["simulation-data-analyzer", "simulation-data-analyzer-mogick", "simulation-report"]:
    with TemporaryDirectory() as tmp:
        with zipfile.ZipFile(dist / (mode + ".zip")) as archive:
            archive.extractall(tmp)
        cfg = json.loads((Path(tmp) / "mcp.json").read_text(encoding="utf-8"))["mcpServers"][mode]
        command = [Path(tmp) / cfg["command"], *cfg.get("args", [])]
        with subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE) as proc:
            def stdio(data):
                proc.stdin.write(data + b"\n")
                proc.stdin.flush()
                return proc.stdout.readline() if "id" in json.loads(data) else None
            try:
                exercise(stdio)
                proc.stdin.close()
                assert proc.wait(timeout=5) == 0
            finally:
                if proc.poll() is None:
                    proc.kill()
                    proc.wait()
    print(mode, "stdio OK")

# 离线校验两种远程配置，网络可用性由独立的在线检查验证。
for package in ("deepwiki", "deepwiki-mogick"):
    with zipfile.ZipFile(dist / (package + ".zip")) as z:
        assert json.loads(z.read("mcp.json"))["mcpServers"][package] == {
            "type": "streamable-http", "url": "https://mcp.deepwiki.com/mcp"}

mode = "materials"
url = "http://127.0.0.1:18765/mcp"
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def http(data):
    req = urllib.request.Request(url, data, {"Content-Type": "application/json",
        "Accept": "application/json, text/event-stream", "MCP-Protocol-Version": "2025-06-18"})
    with opener.open(req, timeout=5) as response:
        return response.read()


with subprocess.Popen([dist / "material-server.exe"]) as proc:
    try:
        for _ in range(30):
            if proc.poll() is not None:
                raise RuntimeError("服务启动失败，请检查端口")
            try:
                exercise(http)
                break
            except urllib.error.HTTPError:
                raise
            except urllib.error.URLError:
                time.sleep(0.1)
        else:
            raise TimeoutError(url)
        assert proc.poll() is None
    finally:
        proc.terminate()
        proc.wait(timeout=5)
print("HTTP OK")
