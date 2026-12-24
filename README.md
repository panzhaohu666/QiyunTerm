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

## 许可和致谢

本项目采用 [Apache License 2.0](LICENSE)，保留 [上游版权声明](NOTICE) 和 [第三方声明](THIRD_PARTY_NOTICES.md)。栖云使用独立设计的图标和字标。Motty 的名称及标志不在其 Apache-2.0 授权范围内，项目名称仅用于说明来源和兼容性。第三方资源适用各自许可证。
