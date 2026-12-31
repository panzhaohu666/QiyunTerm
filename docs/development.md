# 栖云终端开发指南

[Windows 源码构建](../README.md#从源码构建) · [测试与发布](#测试与发布) · [如何确认推送触发了测试](#如何确认推送触发了测试) · [Windows x64 发布](#windows-x64-发布)

## 测试与发布

[Go tests](../.github/workflows/tests.yml) 监听 `main` 的推送、拉取请求，也可在 Actions 中手动运行。

- Ubuntu 运行 `go test -count=1 -timeout=15m ./...`，覆盖根模块中适用于 Linux 的全部包，包括 `cmd/motty` 和 `internal/workbench`。Go 的 `./...` 不跨入嵌套模块。
- Windows 运行应用入口、SFTP、会话导入、监控、国际化、构建信息、RDP 客户端及驱动器重定向包的全部测试，另测工作台的栖云功能、文件传输、分屏、监控和粘贴，并检查 Windows x64 包。
- 在 **Go tests → Run workflow** 勾选 `full_windows`，可运行 `go test -count=1 -p=4 -timeout=30m ./...`。限制同时运行的包数可减少磁盘争用。需要 `/bin/sh` 的进程测试由 Linux 覆盖。受限的本地 Windows 环境可能无法访问命名管道、文件权限、注册表或 CIM，相关测试会说明跳过原因。GitHub 托管 Windows 主机仍执行这些检查。

0.2.1 的 Windows 11 全量测试曾耗时 15 分 28 秒，其中工作台 13 分 39 秒、应用入口约 20 秒。首次出现 48 项失败，复跑仍有 45 项失败。[0.2.2 修复期间的跨平台复测](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51534975055)中，这 45 项有 42 项在 Windows 通过，其余 3 项依赖 `/bin/sh`，由同次通过的 Ubuntu 全量测试覆盖。

### 如何确认推送触发了测试

在 `main` 上执行 `git push origin main` 后，查看最近五次由推送触发的测试。将 `git rev-parse HEAD` 的结果与 `headSha` 比对。提交号一致且 `event` 为 `push`，即可确认本次推送触发了测试。运行结束后，再看 `conclusion` 是否为 `success`。

```powershell
git rev-parse HEAD
gh run list --workflow tests.yml --branch main --event push --limit 5 --json databaseId,event,headSha,status,conclusion
```

新 fork 请先在 Actions 页[启用工作流](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflows-in-forked-repositories)。若由其他工作流写回分支或标签，请注意[仓库自带的 `GITHUB_TOKEN` 产生的推送不会触发下一次工作流](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow)。

若等待后仍未出现对应的 `push` 记录，先确认远端 `main` 仍指向待测提交，再按需手动补测。补测的事件类型为 `workflow_dispatch`，应单独记录。

```powershell
gh workflow run tests.yml --ref main -f full_windows=true
```

<details>
<summary>2026-12-24 推送触发排查记录</summary>

本仓库前四次 `main` 测试均来自 `workflow_dispatch`。在独立分支分别用 Git Data API（`73cbc89`）和普通 `git push`（`158277e`）快进，再取消分支过滤推送（`e6cd648`）。三次均有仓库推送记录，均未产生 `push` 运行。[同一工作流的手动调度](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51534451670)成功。仓库 Actions 已启用，工作流为 `active`，这些记录无法确定 GitHub 服务端未触发的具体原因。独立分支上仅更换 Git 推送方式或删除分支过滤未解决问题。

随后用普通 Git 快进推送到 `main`，提交 `7505117` 在约 3 秒后[自动启动了测试](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51536332049)，事件为 `push`。该次 Windows 测试暴露了短路径问题，后续已修正测试中对临时目录路径的假设。正式版 `qiyun-0.2.2` 对应的提交 `6ab03a0` 已通过 [`main` 推送自动触发的测试](https://github.com/panzhaohu666/QiyunTerm/actions/runs/51540511507)。

</details>

### Windows x64 发布

在 `viva.toml` 和 `internal/buildinfo/buildinfo.go` 中保持同一版本，更新 [CHANGELOG](../CHANGELOG.md)，核对对应提交的测试和[真机验收记录](acceptance.md)。当远端新建指向该提交的 `qiyun-X.Y.Z` 标签时，[Windows release](../.github/workflows/release.yml) 会校验版本、运行栖云回归测试、构建并检查未签名 ZIP。发布作业核对标签指向和 SHA-256 后，创建同名 Release 并附上 `QiyunTerm-X.Y.Z-windows-x64.zip` 和 `SHA256SUMS.txt`。已有同名 Release 时停止。

若推送标签后未出现对应的发布运行，先确认远端标签指向已测提交，且没有同名 Release，再执行 `gh workflow run release.yml --ref qiyun-0.2.2`（将版本改为实际标签）。手动发布只接受已有的 `qiyun-X.Y.Z` 标签，使用相同的构建和校验步骤。

按[源码构建说明](../README.md#从源码构建)准备好 Go、Git 和 Viva 后，可在项目根目录用 Python 3.11 或更新版本试打包。下面的参数仅用于核对版本，不会创建标签或发布，结果保存在 `build\release`。

```powershell
python .\tools\package-windows.py qiyun-0.2.2
```

## Development builds

以下保留上游 Motty 的开发构建说明。文中的应用名、数据目录和 macOS 签名流程适用于上游。栖云终端的配置目录与更新方式见[项目主页](../README.md#栖云做了哪些调整)。

Motty has two kinds of build: the release build, which is what users install,
and the development build, which you run while changing the code. This page
covers how to launch one, where its data lives, how it is signed on macOS, and
which storage format it writes.

### Launch

Build and launch one development binary with:

```sh
make run
```

The binary is built with `-tags dev`, so its window and tray say `Motty Dev`
and its Dock icon carries a red `DEV` badge. The logo and wordmark inside the
window are the release ones, so the interface itself looks like what ships and
the running copy is still told apart at a glance.

Use `make dev` to rebuild and restart when a Go file in this repository or
`../viva` changes. Watch mode needs `fswatch`; one-shot mode does not.
`tools/dev.sh --once` is the same entry point as `make run`.

### Inspecting the interface

A development build has an inspector: press Command+Option+Shift+I (Control+Alt+Shift+I on
Windows and Linux) to cycle it. It first names the control under the pointer
(its identity, role, accessible name, bounds and state), then outlines every
control of the frame, then turns off. It is the real-window view of what
`tree` lists in a headless run, and it is not part of a release build.

A headless script can record an interaction as frames with the input drawn on
them, so a clip shows where a press landed and which keys were typed:

```text
click "New Host"
record /tmp/new-host 800 60 input
```

### Data directories

Development builds use `motty-dev` under the platform's configuration
directory, separate from the release build's unchanged `motty` directory.
Their vault keys also use a separate system-secret namespace, so the two
default copies can run side by side without upgrading each other's databases.

When an unused default development profile finds release data, its first-run
dialog offers **Import copy** or **Start empty**. Import reads the release
profile without changing it, copies hosts, shared settings and trusted keys,
and optionally re-encrypts saved passwords under the development key. It never
copies open sessions or cloud logins. Closing the dialog postpones the choice;
failures stay visible and unfinished imports can resume without replacing
current hosts or passwords. Existing profiles and explicit `MOTTY_DATA_DIR`
profiles are not auto-imported, but they can still restore an encrypted backup
through Backup & sync.

`MOTTY_DATA_DIR` still overrides the directory. Use disposable data and test
credentials for destructive tests: profiles within one build variant still
share its system-secret namespace. Never point a development build at
production data or configure production cloud sync unless that shared access is
intentional. Portable development builds use `motty-dev-data`, not
`motty-data`.

### macOS signing

On macOS the standard entry creates or reuses a private local development
signing identity under
`~/Library/Application Support/motty/development-signing`. The first access
may require one system Keychain authorization. Subsequent content-different
rebuilds reuse that authorization while the same identity and unlocked Keychain
remain available. This does not bypass a locked Keychain, a changed ACL or an
explicit identity change. A signing or verification failure stops the launch
instead of silently running an unsigned build.

Use an explicit certificate without creating the default identity with
`MOTTY_DEV_SIGN_IDENTITY='Developer ID Application: …' make run`. Use
`MOTTY_DEV_SIGN_IDENTITY=none make run` only for an intentional unsigned run;
the entry warns that Keychain authorization may repeat. `go run ./cmd/motty`
is release behaviour, while `go run -tags dev ./cmd/motty` bypasses the signing
helper and is intended only for diagnosis.

### Storage compatibility

Configuration epoch 23 introduces lossless field updates. Compatible additions
to JSON objects no longer require a format bump; unknown fields and records
survive saves, sync and backup restoration. Conflicting edits fail rather than
overwrite unread data. Arrays remain atomic, so incompatible element changes
still require a new epoch. Application writer versions are diagnostic only.

Older epochs (including 19–22) upgrade once; already released older binaries
cannot read epoch 23. Do not edit the database's format number to bypass this
protection. See
[storage compatibility](../tools/README.md#storage-compatibility).
