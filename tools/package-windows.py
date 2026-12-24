#!/usr/bin/env python3
"""Build the unsigned portable ZIP from the project root (Windows, Python 3.11+)."""

import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tomllib
import zipfile


ROOT = Path.cwd()
VIVA = ROOT.parent / "viva"
OUT = ROOT / "build/release"


def output(*args):
    return subprocess.check_output(args, encoding="utf-8").strip()


def notices():
    for name in ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md"):
        yield name, Path(name)
        yield f"licenses/Viva/{name}", VIVA / name
    for name in output("git", "ls-files", "*LICENSE*", "*NOTICE*").splitlines():
        if "/" in name:
            yield "licenses/" + name, Path(name)

    # Include only modules linked into the desktop program, including local replaces.
    template = "{{if .Module}}{{.Module.Path}}|{{.Module.Dir}}{{end}}"
    modules = output("go", "list", "-deps", "-f", template, "./cmd/motty")
    for row in sorted(set(modules.splitlines())):
        module, location = row.split("|", 1)
        if module in ("motty", "github.com/vivaui/viva"):
            continue
        prefixes = ("LICENSE", "LICENCE", "NOTICE", "COPYING", "COPYRIGHT", "AUTHORS", "PATENTS")
        files = [p for p in Path(location).iterdir() if p.is_file() and p.name.upper().startswith(prefixes)]
        if not files:
            sys.exit(f"No license or notice found for {module}")
        for path in sorted(files):
            yield f"licenses/go/{module}/{path.name}", path


def package(tag):
    version = tomllib.loads(Path("viva.toml").read_text(encoding="utf-8"))["app"]["version"]
    if tag != f"qiyun-{version}" or not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        sys.exit(f"Expected qiyun-{version} matching viva.toml (qiyun-X.Y.Z)")

    head = output("git", "rev-parse", "HEAD")
    name = f"QiyunTerm-{version}-windows-x64.zip"
    OUT.mkdir(parents=True, exist_ok=True)
    exe = ROOT / "build/dist/QiyunTerm.exe"
    subprocess.run(["go", "run", "./cmd/viva", "build", "-C", ROOT, "--target", "windows",
                    "--arch", "amd64", "-o", exe], cwd=VIVA, check=True)
    metadata = output("go", "version", "-m", exe)
    expected = ("GOOS=windows", "GOARCH=amd64", "-trimpath=true", f"vcs.revision={head}")
    if not all(item in metadata for item in expected):
        sys.exit("Unexpected Windows build or source revision")
    if os.getenv("GITHUB_ACTIONS") and "vcs.modified=false" not in metadata:
        sys.exit("Refusing to release a modified checkout")

    files = dict(notices())
    files[exe.name] = exe
    conpty = Path("internal/localshell/conpty")
    hashes = (conpty / "NOTICE.md").read_text(encoding="utf-8")
    for binary in ("conpty.dll", "x64/OpenConsole.exe", "arm64/OpenConsole.exe"):
        path = conpty / "x64" / binary
        if hashlib.sha256(path.read_bytes()).hexdigest() not in hashes:
            sys.exit(f"ConPTY checksum mismatch for {path}")
        files[f"conpty/x64/{binary}"] = path

    guide = f"""栖云终端 QiyunTerm {version} | Windows x64

本版本未签名。请先核对 SHA256SUMS.txt，再完整解压并运行 QiyunTerm.exe。
保留同目录下的 conpty 文件夹。升级前请退出程序并备份 %APPDATA%\\qiyunterm。
将新版解压到新目录即可继续使用已有连接，无需重新导入。

首次使用可选择「新建主机」，或通过「导入/导出」→「从其他软件导入」迁移 FinalShell 连接。
预览并核对后选择「仅导入连接」。密码和私钥需要重新提供。首次登录请核对主机指纹。
登录后监控会通过 SSH 读取远端资源使用情况。可在设置中搜索「默认显示」调整监控和文件面板。
请勿上传包含账号、密码、密钥、地址和终端输出的日志或配置。

使用说明和源代码 https://github.com/panzhaohu666/QiyunTerm/tree/{head}
许可及归属信息见 LICENSE、NOTICE、THIRD_PARTY_NOTICES.md 和 licenses 文件夹。
"""
    archive = OUT / (name + ".tmp")
    with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=7) as package_zip:
        for member, source in files.items():
            package_zip.write(source, member)
        package_zip.writestr("使用说明.txt", guide.encode("utf-8-sig"))
    with zipfile.ZipFile(archive) as package_zip:
        if package_zip.testzip() is not None:
            sys.exit("ZIP integrity check failed")
    with archive.open("rb") as stream:
        checksum = hashlib.file_digest(stream, "sha256").hexdigest()
    archive.replace(OUT / name)
    line = f"{checksum}  {name}"
    (OUT / "SHA256SUMS.txt").write_text(line + "\n", encoding="ascii", newline="\n")
    print(line)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("Usage: python tools/package-windows.py qiyun-X.Y.Z")
    package(sys.argv[1])
