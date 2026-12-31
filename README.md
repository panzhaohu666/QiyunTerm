<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img alt="QiyunTerm" width="280" src="assets/logo-light.svg">
  </picture>
</p>

<h1 align="center">栖云终端</h1>
<p align="center">栖云终端是基于 Motty 的中文 SSH 桌面客户端，集成分屏终端、服务器监控和底部 SFTP 文件面板。</p>

<p align="center">
  <a href="https://github.com/panzhaohu666/QiyunTerm/actions/workflows/tests.yml"><img src="https://github.com/panzhaohu666/QiyunTerm/actions/workflows/tests.yml/badge.svg?branch=main" alt="Go tests"></a>
  <a href="https://github.com/panzhaohu666/QiyunTerm/releases/latest"><img src="https://img.shields.io/github/v/release/panzhaohu666/QiyunTerm?sort=date&amp;label=Release&amp;color=2563eb" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-0d9488" alt="Apache-2.0"></a>
  <a href="#第一次连接"><img src="https://img.shields.io/badge/Windows-x64-0078d4" alt="Windows x64"></a>
</p>

<p align="center">
  <a href="https://github.com/panzhaohu666/QiyunTerm/releases/latest"><strong>下载 Windows x64 正式版</strong></a> ·
  <a href="CHANGELOG.md">更新日志</a> ·
  <a href="https://github.com/panzhaohu666/QiyunTerm/issues">问题反馈</a> ·
  <a href="README.ja.md" lang="ja">日本語</a>
</p>

![左侧资源监控，右上 SSH 终端，下方 SFTP 文件列表](assets/qiyun-workspace.png)

*栖云终端在测试环境中的实际界面。主机、文件、命令输出与资源曲线均为模拟数据。*

**目录**　[功能](#功能) · [第一次连接](#第一次连接) · [FinalShell 迁移](#从-finalshell-迁移) · [截图](#截图) · [项目来源与升级](#栖云做了哪些调整) · [源码构建](#从源码构建) · [验证状态](#验证状态) · [许可和致谢](#许可和致谢)

## 功能

- **SSH 终端与分屏**　并排打开多个终端，一边执行命令，一边查看日志。
- **底部 SFTP**　在终端下方浏览远端目录、上传和下载文件。
- **服务器监控**　在左侧查看 CPU、内存、磁盘和网络使用情况。
- **FinalShell 连接导入**　先预览 SSH 主机，核对分组和重复项后再导入。
- **中文界面与主题**　默认显示简体中文，可切换深浅色外观或[自定义终端配色](docs/custom-themes.md)。

## 第一次连接

1. 从 [最新正式版](https://github.com/panzhaohu666/QiyunTerm/releases/latest) 下载 Windows x64 压缩包，对照同页的 `SHA256SUMS.txt` 核对 SHA-256 后完整解压。当前版本没有代码签名。
2. 打开 `QiyunTerm.exe`。同目录的 `conpty` 用于 Windows 本地终端，请保留整个文件夹。
3. 选择「新建主机」，填写主机、端口和用户名。首次连接时，请通过可信渠道核对主机指纹。
4. 服务器支持相应通道时，左侧会显示资源监控，底部会打开 SFTP。拖动分隔线可调整面板大小。在设置中搜索「默认显示」，可分别关闭这两个面板。

> 资源监控会通过 SSH 在远端运行统计命令。若跳板机只允许单一通道，建议在连接前关闭监控和 SFTP 的自动显示。

## 从 FinalShell 迁移

1. 在主机页选择「导入/导出」→「从其他软件导入」→「FinalShell」。
2. 选择同时包含 `config.json` 和 `conn` 的数据文件夹。Windows 上可以在地址栏输入 `%LOCALAPPDATA%\finalshell`，如果安装在其他位置，请选择实际的数据文件夹。
3. 预览窗口会列出待新增的 SSH 主机，并显示重复和不支持的连接数量。核对分组、名称、用户名、地址和端口，再点「仅导入连接」。点「取消」或关闭窗口不会保存。

密码和私钥需要重新提供。从 0.1.x 升级的用户可以继续使用已有连接，无需重复导入。

## 截图

以下截图来自栖云终端中文界面的测试环境，主机、文件和监控数据均为模拟数据，不代表真实设备。

<table>
  <tr>
    <td align="center" width="50%">
      <a href="assets/qiyun-sftp.png"><img src="assets/qiyun-sftp.png" alt="SSH 终端显示订单服务状态和访问日志，底部 SFTP 面板列出同一目录的文件"></a><br>
      <strong>SFTP 文件管理</strong>
    </td>
    <td align="center" width="50%">
      <a href="assets/qiyun-monitor.png"><img src="assets/qiyun-monitor.png" alt="左侧监控 CPU、内存、磁盘和网络，右侧两个终端分别显示服务检查和访问日志"></a><br>
      <strong>终端分屏与服务器监控</strong>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="assets/qiyun-hosts.png"><img src="assets/qiyun-hosts.png" alt="按测试与构建、数据服务和应用服务分组的主机列表，显示协议、标签和连接状态"></a><br>
      <strong>主机分组</strong>
    </td>
    <td align="center">
      <a href="assets/qiyun-colors.png"><img src="assets/qiyun-colors.png" alt="深色界面的终端设置页，展示精选配色、字体和行高选项"></a><br>
      <strong>终端配色</strong>
    </td>
  </tr>
</table>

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

保留上游的模块名和 `cmd/motty` 入口以简化后续合并。仓库内原有的网站、发布脚本和其他平台资料来自上游，栖云目前仅提供 Windows x64 构建。贡献代码前请运行相关 Go 测试。提交问题时请附上版本、系统和复现步骤，并隐去地址、用户名及凭据。

## 测试与发布

推送到 `main` 或提交拉取请求时，[Go tests](.github/workflows/tests.yml) 会运行 Ubuntu 根模块全量测试、Windows 回归测试和打包检查。新建 `qiyun-X.Y.Z` 标签会触发 [Windows 发布流程](.github/workflows/release.yml)，生成未签名的 ZIP 和 `SHA256SUMS.txt`。

维护者可查阅[如何确认推送触发了测试](docs/development.md#如何确认推送触发了测试)。

### 验证状态

[正式版 qiyun-0.2.2](https://github.com/panzhaohu666/QiyunTerm/releases/tag/qiyun-0.2.2)（`6ab03a0`）

| 项目 | 结果 | 记录 |
| --- | --- | --- |
| Go tests | 通过 | [推送检查](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51540511507) · [Windows 和 Ubuntu 全量测试](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51540539421) |
| Windows 发布工作流 | 通过 | [构建、校验与发布](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51547583860) |
| 真机验收 | **4 项通过，28 项待实测** | [验收清单](docs/acceptance.md) · [2026-12-31 验收记录](docs/acceptance.md#2026-12-31-验收记录) |

## 许可和致谢

本项目采用 [Apache License 2.0](LICENSE)，保留 [上游版权声明](NOTICE) 和 [第三方声明](THIRD_PARTY_NOTICES.md)。栖云使用独立设计的图标和字标。Motty 的名称及标志不在其 Apache-2.0 授权范围内，项目名称仅用于说明来源和兼容性。第三方资源适用各自许可证。
