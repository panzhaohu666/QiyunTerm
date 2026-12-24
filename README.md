<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img alt="QiyunTerm" width="280" src="assets/logo-light.svg">
  </picture>
</p>

<h1 align="center">栖云终端</h1>
<p align="center">一个窗口里看服务器负载、执行命令、传文件。</p>
<p align="center">
  <a href="https://github.com/panzhaohu666/QiyunTerm/releases/latest">Windows x64 正式版</a> ·
  <a href="https://github.com/panzhaohu666/QiyunTerm/issues">问题反馈</a> ·
  <a href="LICENSE">Apache-2.0</a>
</p>

![左侧资源监控，右上 SSH 终端，下方 SFTP 文件列表](assets/qiyun-workspace.png)

*栖云终端在测试环境中的实际界面。主机、文件、命令输出与资源曲线均为模拟数据。*

## 第一次连接

1. 从 [最新正式版](https://github.com/panzhaohu666/QiyunTerm/releases/latest) 下载 Windows x64 压缩包，核对 SHA-256 后完整解压。当前版本没有代码签名。
2. 打开 `QiyunTerm.exe`。同目录的 `conpty` 用于 Windows 本地终端，请保留整个文件夹。
3. 选择「新建主机」，填写主机、端口和用户名。首次连接时，请通过可信渠道核对主机指纹。
4. 服务器支持相应通道时，左侧显示 CPU、内存、磁盘和网络，底部打开 SFTP。可以直接拖动分隔线，或在设置中搜索「默认显示」分别关闭面板。资源监控会通过 SSH 在远端运行统计命令。对仅允许单一通道的跳板机，建议先关闭两项自动显示。

## 从 FinalShell 迁移

1. 在主机页选择「导入/导出」→「从其他软件导入」→「FinalShell」。
2. 选择同时包含 `config.json` 和 `conn` 的数据文件夹。Windows 上可以在地址栏输入 `%LOCALAPPDATA%\finalshell`，如果安装在其他位置，请选择实际的数据文件夹。
3. 预览窗口会列出待新增的 SSH 主机，并显示重复和不支持的连接数量。核对分组、名称、用户名、地址和端口，再点「仅导入连接」。点「取消」或关闭窗口不会保存。

密码和私钥需要重新提供。从 0.1.x 升级的用户可以继续使用已有连接，无需重复导入。

## 栖云做了哪些调整

栖云终端是 [Motty](https://github.com/t8y2/motty/tree/13822f6f60f934aeba2f8824f6167ceadc452348) 的独立社区分支，使用 Go 和 [Viva](https://github.com/vivaui/viva) 构建。SSH、SFTP、分屏、主机分组、端口转发和资源采样来自上游。

- 桌面版默认简体中文，可在设置中切换。新配置采用左侧监控和底部文件面板，手动调整后保留选择。
- 使用独立图标、应用标识、凭据服务名和配置目录。Windows 默认将数据保存在 `%APPDATA%\qiyunterm`。请勿把这个目录、私钥或日志上传到公共仓库。
- 桌面版通过本项目 Releases 手动更新，不检查或安装上游更新。退出应用后，将新版解压到新目录运行即可。升级前请备份配置。

## 从源码构建

在 Windows 11 x64 上准备 Git 和 Go 1.26.11 或更新版本。以下命令适用于 PowerShell。两个仓库需要位于同一个父目录，`go.mod` 会从 `..\viva` 加载框架。

```powershell
git clone https://github.com/panzhaohu666/QiyunTerm.git
git clone https://github.com/vivaui/viva.git
git -C .\viva switch --detach 9383216e3928c295e1b27a3c35d08034ce3ccf0d

Set-Location .\QiyunTerm
go test -count=1 -run '^TestQiyun' ./cmd/motty ./internal/workbench
Set-Location ..\viva
go run ./cmd/viva build -C ..\QiyunTerm --target windows --arch amd64
Set-Location ..\QiyunTerm
New-Item -ItemType Directory -Path .\build\dist\conpty -Force | Out-Null
Copy-Item -Path .\internal\localshell\conpty\x64 -Destination .\build\dist\conpty -Recurse
.\build\dist\QiyunTerm.exe
```

保留上游的模块名和 `cmd/motty` 入口以简化后续合并。仓库内原有的网站、发布脚本和其他平台资料来自上游，栖云首版仅提供 Windows x64 构建。贡献代码前请运行相关 Go 测试。提交问题时请附上版本、系统和复现步骤，并隐去地址、用户名及凭据。

## 测试与发布

[Go tests](.github/workflows/tests.yml) 监听 `main` 的推送、拉取请求，也可在 Actions 中手动运行。

- Ubuntu 运行 `go test -count=1 -timeout=15m ./...`，覆盖根模块中适用于 Linux 的全部包，包括 `cmd/motty` 和 `internal/workbench`。Go 的 `./...` 不跨入嵌套模块。
- Windows 运行应用入口、SFTP、会话导入、监控、国际化、构建信息、RDP 客户端及驱动器重定向包的全部测试，另测工作台的栖云功能、文件传输、分屏、监控和粘贴，并检查 Windows x64 包。
- 在 **Go tests → Run workflow** 勾选 `full_windows`，可运行 `go test -count=1 -p=4 -timeout=30m ./...`。限制同时运行的包数可减少磁盘争用。需要 `/bin/sh` 的进程测试由 Linux 覆盖。受限的本地 Windows 环境可能无法访问命名管道、文件权限、注册表或 CIM，相关测试会说明跳过原因。GitHub 托管 Windows 主机仍执行这些检查。

0.2.1 的 Windows 11 全量测试曾耗时 15 分 28 秒，其中工作台 13 分 39 秒、应用入口约 20 秒。首次出现 48 项失败，复跑仍有 45 项失败。[0.2.2 修复期间的跨平台复测](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51534975055)中，这 45 项有 42 项在 Windows 通过，其余 3 项依赖 `/bin/sh`，由同次通过的 Ubuntu 全量测试覆盖。

### 如何确认推送触发了测试

在本 fork 上，前四次 `main` 的测试均来自 `workflow_dispatch`。2026-12-24 在独立分支分别用 Git Data API（`73cbc89`）和普通 `git push`（`158277e`）快进，再取消分支过滤推送（`e6cd648`）。三次均有仓库推送记录，均未产生 `push` 运行。[同一工作流的手动调度](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51534451670)成功。仓库 Actions 已启用，工作流为 `active`，这些记录无法确定 GitHub 服务端未触发的具体原因。独立分支上仅更换 Git 推送方式或删除分支过滤未解决问题。

随后用普通 Git 快进推送到 `main`，提交 `7505117` 在约 3 秒后[自动启动了测试](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51536332049)，事件为 `push`。该次 Windows 测试暴露了短路径问题，后续已修正测试中对临时目录路径的假设。建议优先使用普通 `git push origin main`，并按提交号确认运行记录。

推送后按提交号核对事件。等 GitHub 登记运行后，若仍未查到对应 `push`，确认远端 `main` 仍指向待测提交，再执行下列手动补测命令。补测结果单独记为 `workflow_dispatch`。

```powershell
gh run list --workflow tests.yml --branch main --event push --limit 5 --json databaseId,event,headSha,status,conclusion
# 仅在需要补测时执行
gh workflow run tests.yml --ref main -f full_windows=true
```

新 fork 请先在 Actions 页[启用工作流](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflows-in-forked-repositories)。若由其他工作流写回分支或标签，请注意[仓库自带的 `GITHUB_TOKEN` 产生的推送不会触发下一次工作流](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow)。

### Windows x64 发布

在 `viva.toml` 和 `internal/buildinfo/buildinfo.go` 中保持同一版本，更新 [CHANGELOG](CHANGELOG.md)，核对对应提交的测试和[真机验收记录](docs/acceptance.md)。当远端新建指向该提交的 `qiyun-X.Y.Z` 标签时，[Windows release](.github/workflows/release.yml) 会校验版本、运行栖云回归测试、构建并检查未签名 ZIP。发布作业核对标签指向和 SHA-256 后，创建同名 Release 并附上 `QiyunTerm-X.Y.Z-windows-x64.zip` 和 `SHA256SUMS.txt`。已有同名 Release 时停止。

若推送标签后未出现对应的发布运行，先确认远端标签指向已测提交，且没有同名 Release，再执行 `gh workflow run release.yml --ref qiyun-0.2.2`（将版本改为实际标签）。手动发布只接受已有的 `qiyun-X.Y.Z` 标签，使用相同的构建和校验步骤。

按上文准备好 Go、Git 和 Viva 后，可在项目根目录用 Python 3.11 或更新版本试打包。下面的参数仅用于核对版本，不会创建标签或发布，结果保存在 `build\release`。

```powershell
python .\tools\package-windows.py qiyun-0.2.2
```

## 许可和致谢

本项目采用 [Apache License 2.0](LICENSE)，保留 [上游版权声明](NOTICE) 和 [第三方声明](THIRD_PARTY_NOTICES.md)。栖云使用独立设计的图标和字标。Motty 的名称及标志不在其 Apache-2.0 授权范围内，项目名称仅用于说明来源和兼容性。第三方资源适用各自许可证。
