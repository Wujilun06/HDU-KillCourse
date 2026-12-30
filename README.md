# HDU-KillCourse · Windows 安全加固版

杭电选课辅助工具，支持查询并导出主修、选修、体育和特殊课程，定时选退课，以及在出现余量时尝试选课。本仓库基于 [cr4n5/HDU-KillCourse](https://github.com/cr4n5/HDU-KillCourse) 维护，Windows 版使用当前用户的系统密钥保护配置。首次使用可以选择钉钉扫码，无需填写学校密码。

**Windows x64 · v1.4.9-secure.3**　[下载完整 ZIP（推荐）](https://github.com/Wujilun06/HDU-KillCourse/releases/download/v1.4.9-secure.3/HDU-KillCourse-v1.4.9-secure.3-windows-amd64.zip) · [下载独立 EXE](https://github.com/Wujilun06/HDU-KillCourse/releases/download/v1.4.9-secure.3/HDU-KillCourse-v1.4.9-secure.3-windows-amd64.exe) · [SHA-256 校验文件](https://github.com/Wujilun06/HDU-KillCourse/releases/download/v1.4.9-secure.3/SHA256SUMS.txt) · [查看最新发布](https://github.com/Wujilun06/HDU-KillCourse/releases/latest)

**首次升级到自动更新版**　使用 `secure.2` 或更早版本的用户请先手动下载一次。从本版起，发现新版后输入 **Y** 并回车即可下载、校验、替换和重启，直接回车跳过。[查看更新与恢复步骤](#windows-自动更新)

ZIP 内含程序、中文使用说明、许可证和 EXE 校验值。解压即可使用，无需安装 Go。程序未进行 Windows 代码签名，建议运行前核对校验值。

> [!WARNING]
> **定时模式下，勾选表示选课，取消勾选表示退课。** 不想操作的课程请点击「删除」移除整行。开始时间已过时，程序会在登录并获取课程后立即处理。首次运行请先删除示例课程，检查日期和时间。

[版本对比](#版本对比) · [首次使用](#首次使用) · [选课与退课](#选课与退课) · [自动更新](#windows-自动更新) · [旧版迁移](#旧版迁移) · [常见问题](#常见问题) · [源码构建](#源码构建)

<details>
<summary>如何在 Windows 上校验下载文件</summary>

从上方下载校验文件，在下载目录打开 PowerShell，按实际下载的文件选择一行运行。

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath ".\HDU-KillCourse-v1.4.9-secure.3-windows-amd64.zip"
Get-FileHash -Algorithm SHA256 -LiteralPath ".\HDU-KillCourse-v1.4.9-secure.3-windows-amd64.exe"
```

将输出的 `Hash` 与发布页 `SHA256SUMS.txt` 中**同名文件**的值逐位比较，大小写不影响结果。不一致时请停止运行并从本仓库重新下载。[PowerShell 校验命令说明](https://learn.microsoft.com/zh-cn/powershell/module/microsoft.powershell.utility/get-filehash)

</details>

## 版本对比

下表对比[上游 v1.4.9 发布版](https://github.com/cr4n5/HDU-KillCourse/releases/tag/v1.4.9)与[本仓库 v1.4.9-secure.3](https://github.com/Wujilun06/HDU-KillCourse/releases/tag/v1.4.9-secure.3)。上游在发布后也加入了[凭据加密和配置页鉴权](https://github.com/cr4n5/HDU-KillCourse/pull/25)、[日志脱敏](https://github.com/cr4n5/HDU-KillCourse/pull/26)。本版从包含这些改动的 [`8426f03`](https://github.com/cr4n5/HDU-KillCourse/commit/8426f03d3254b77a3e85ab30cd35b5d15b1cc04b) 继续加固。

| 项目 | 上游发布版 v1.4.9 | 本仓库 Windows 安全加固版 |
| --- | --- | --- |
| 本地配置 | 账号、密码、Cookie 和邮箱授权码以明文写入 JSON | Windows DPAPI 加密整份配置，无需生成同目录密钥文件 |
| 配置页访问 | 监听所有网络接口，读写配置无需认证 | 仅监听本机随机端口，读写需授权，进入登录前关闭服务 |
| 配置页传输 | 通过 HTTP 读写完整配置，回显已保存密码 | 页面仍通过本机 HTTP 加载，配置正文用 AES-GCM 加密，不回传已存密码和 Cookie |
| 日志 | 应用日志可能包含密码，调试日志可能包含会话信息 | 停止自动写入日志文件，控制台隐藏登录账号和密码 |
| 学校登录 | 登录表单使用 HTTPS，CAS 回调参数含 HTTP 地址 | 使用 HTTPS 回调，拒绝 HTTP 降级及未允许的目标站点 |
| 邮件通知 | SMTP 端口 25，跳过证书验证 | 仅用端口 465，要求 TLS 1.2 或更高版本并验证服务器证书 |

[查看加固提交与测试代码](https://github.com/Wujilun06/HDU-KillCourse/commit/62ba4db36a3a25b2c45927ecd67230fdd0b0ace2)。发布前已做本地模拟凭据测试，未使用真实学校账号或邮箱验证。

## 首次使用

### 1. 启动配置页

1. 将 ZIP 解压到仅自己使用、可写入的文件夹，例如 `D:\HDU-KillCourse`。已有旧配置时，先阅读[旧版迁移](#旧版迁移)。
2. 双击 EXE，保留终端窗口。看到「配置页面」后，**先不要按 Enter**。
3. 在本机 Edge 或 Chrome 中打开终端显示的完整链接，格式类似 `http://127.0.0.1:随机端口/#临时密钥`。请复制到最后一个字符，包含 `#` 后的部分。不要分享链接、二维码或终端截图。

### 2. 选择登录方式

| 方式 | 配置页操作 |
| --- | --- |
| 钉钉扫码（推荐） | 选择「CAS 登录优先」，勾选「启用钉钉二维码登录」。密码可留空。保存并在终端按 Enter 后，用钉钉扫描终端中的二维码。 |
| 数字杭电 CAS | 选择「CAS 登录优先」，关闭钉钉扫码，填写数字杭电账号和密码。 |
| 新正方 NewJW | 选择「NewJW 登录优先」，填写新正方教务系统账号和密码。 |

- **Cookies** 启用后会优先尝试已保存的会话，有效时可能不会出现二维码。通常无需手填 `JSESSIONID` 和 `route`。希望每次扫码，可取消「启用 Cookies」并保存。
- **密码框** 在同一账号下留空会保留已存密码。切换账号时请重新输入对应密码。启用扫码不会自动清除以前保存的密码。
- **User-Agent** 通常留空即可。

### 3. 首次只导出课程表

学校开放「任务落实查询」后，可以先获取真实的教学班名称，再配置选课任务。

1. 填写目标学年和学期。例如 `2026-2027-1` 对应学年 `2026`、学期 `1`。第二学期填 `2`。
2. 关闭「启用蹲课」，点击「删除」移除**所有课程行**，包括示例行。不要保留空白行。将开始时间设在未来，格式为 `YYYY-MM-DD HH:mm:ss`，留出导出和退出的时间。
3. 点击「保存配置」。看到成功提示后，回终端按 **Enter**。程序会关闭配置页、登录并获取课程信息。使用扫码时按终端提示确认。
4. 等待终端显示「获取课程信息成功」。检查运行目录中的 `course.json` 和 Excel，例如 `2026-2027_1_任务落实情况课程导出.xlsx`。在等待开始时间时按 **Ctrl+C** 结束本次任务，看到退出提示后按 Enter。
5. 打开 Excel 的「课程信息」工作表，复制第一列 **教学班名称**。不要只复制课程号或课程名称。

## 选课与退课

重新启动 EXE，用本次生成的新链接打开配置页。点击「新增课程」，每行粘贴一个完整教学班名称，例如 `(2026-2027-1)-C2092011-01`。示例仅演示格式，请以当学期实际导出为准。同一教学班只填一次。

| 操作 | 定时选退课（关闭蹲课） | 蹲课（开启蹲课） |
| --- | --- | --- |
| 勾选课程 | 到时尝试选课 | 查询余量，有余量时尝试选课 |
| 取消勾选 | **到时尝试退课** | 跳过，不退课 |
| 执行时间 | 按北京时间 UTC+8，在指定时间按列表顺序处理 | 登录并获取课程后开始查询，不等待定时时间 |
| 需要设置 | 开始时间，例如 `2027-01-05 12:00:00`，可用 ↑ ↓ 调整顺序 | 至少勾选一门课，查询间隔填正整数秒，例如 `60`，遵守学校访问频率规定 |

**邮件提醒（可选）** 仅用于蹲课。勾选「启用 SMTP」，填写服务器主机名、邮箱用户名、邮箱服务商提供的授权码和收件地址。主机名不用加协议或端口。更换服务器或用户名后须重新填写授权码，关闭 SMTP 并保存会清除授权码。

**执行前** 核对学期、教学班、勾选状态和时间，尤其是从蹲课切回定时模式时。保存成功后回终端按 Enter，保持电脑唤醒、网络连接和终端运行。已保存的配置无需修改时，请先处理更新提示，等终端显示配置链接后再按 Enter。

**执行后** 请到教务系统核对实际课表。程序提示完成只表示本次处理结束。需要停止时按 Ctrl+C，已提交的操作不会自动撤销。

## Windows 自动更新

从 `v1.4.9-secure.3` 起，Windows x64 版会在打开配置页前检查[本仓库最新正式版](https://github.com/Wujilun06/HDU-KillCourse/releases/latest)。`secure.2` 及更早的程序需要先手动换用支持自动更新的 EXE。

1. 发现更高版本且存在匹配的 EXE 和校验文件时，终端会显示版本、下载地址和大小。输入 **Y** 或 **yes** 并回车确认。直接按回车或输入其他内容会跳过本次更新，不下载附件。
2. 确认后，程序下载 `SHA256SUMS.txt` 和 Windows x64 EXE，核对长度、SHA-256 和 GitHub 提供的附件摘要。缺少校验值、下载中断或校验失败时，继续运行当前版本。
3. 校验通过后，程序备份旧 EXE，在原路径安装并启动新版。**文件名保持不变，请以启动横幅中的版本为准。** 更新器沿用原工作目录与 Windows 用户，不读写配置、密钥和课程缓存。配置页将在新进程中打开。
4. 若替换或启动进程失败，程序会尝试恢复旧版。新版能正常使用后，可自行清理程序目录中的 `.hdu-update-*.bak`。如需手动恢复，请退出程序，将对应备份改为原 EXE 名称后重新启动。

请在自己有写权限的私人目录运行。校验值与 EXE 来自同一 GitHub 发布，SHA-256 可检测内容不一致，不能证明发布者身份。其他系统仍使用手动更新。

<details>
<summary>发布者须知</summary>

后续版本须提高 `vars.Version`，发布同名正式标签并设置为 Latest。请在发布前上传以下两个附件，以便已安装的程序更新。

- `HDU-KillCourse-<完整标签>-windows-amd64.exe`，从 `./cmd/HDU-KillCourse` 构建。
- `SHA256SUMS.txt`，其中须有唯一一行包含 EXE 的 64 位十六进制 SHA-256、两个空格和完整文件名。可另列 ZIP 校验值。

配置文件和旧密钥不应放入发布包。GitHub 的预发布版本与草稿不会触发安装。

</details>

## 旧版迁移

从 `v1.4.9-secure.1` 或 `v1.4.9-secure.2` 升级时，请手动下载本页的新版本。退出旧程序后，在原电脑和 Windows 账号下，将新 EXE 放到原运行目录并启动即可沿用配置。

- **重新配置** 在新的私人目录中运行 EXE，通过配置页重新填写。旧版和加固版请使用不同目录。
- **沿用配置** 程序首次读取可识别的旧 `config.json` 时，会自动迁移并覆盖该文件。若旧配置已由上游源码版加密，迁移时还需要原来的 `.hdu-killcourse.key`。请在迁移前妥善保管原件，确认新版本能重新读取配置后再处理旧文件。
- **历史数据** 程序不会清除旧日志、密钥和备份。检查旧目录下的 `log_files/app.log`、`log_files/debug.log` 及配置副本。若曾向他人泄露凭据，请更改相关密码、注销旧会话并撤销旧邮箱授权码。

Windows 版通过[当前用户的 DPAPI](https://learn.microsoft.com/zh-cn/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) 保护配置。换电脑或 Windows 账号后通常需要重新配置。以同一用户身份运行的程序仍可能访问数据。课程缓存和导出的 Excel 也未加密，请妥善保管。非 Windows 构建仍采用上游的文件密钥方案。

## 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 配置页刷新后打不开或无法编辑 | 重新打开终端中的完整链接。按过 Enter 后服务已关闭，需重新启动程序获取新链接。 |
| 配置验证失败 | 检查是否选了扫码或填写了有效账号密码，删除空白课程行，核对教学班名称中的学年学期。若启用蹲课，检查间隔和邮件必填项。 |
| 没有导出新的 Excel | 程序会优先读取匹配学期的 `course.json`。如需刷新，退出程序，移走旧缓存并关闭打开的 Excel，再按首次导出步骤运行。确认学校已开放查询。 |
| Windows 无法解密配置 | 确认正在使用原电脑和 Windows 账号。保留原文件，将其移出运行目录，再启动程序重新配置。请勿直接编辑密文。 |
| CAS 登录失败或提示阻止跳转 | 若学校只允许 HTTP 回调，本版会停止该跳转。可尝试 NewJW 登录，或通过官方教务系统办理。 |
| 程序提示有新版本 | 从 `v1.4.9-secure.2` 起，程序只检查[本仓库的最新正式发布](https://github.com/Wujilun06/HDU-KillCourse/releases/latest)。`secure.2` 仅提供下载提示。`secure.3` 起可以[确认后自动更新](#windows-自动更新)。 |

## 源码构建

在 Windows x64 上安装 Git 和 Go。发布包使用 Go 1.27.5 构建。以下命令检出与发布包对应的 [v1.4.9-secure.3 构建提交](https://github.com/Wujilun06/HDU-KillCourse/commit/1f7fc0fff6ecba7c631fe8017aa2fa37947e11a7)。

```powershell
git clone --branch v1.4.9-secure.3 https://github.com/Wujilun06/HDU-KillCourse.git
Set-Location HDU-KillCourse
go mod download
go mod verify
go test ./...
go vet ./...
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o HDU-KillCourse.exe ./cmd/HDU-KillCourse
```

## 来源与许可

感谢 [cr4n5/HDU-KillCourse](https://github.com/cr4n5/HDU-KillCourse) 及上游贡献者。请遵守学校选课规定，仅使用自己的账号。[Apache License 2.0](./LICENSE) · [维护文档](./Doc/MAINTENANCE.md)

<details>
<summary>上游使用声明</summary>

> 本项目仅供学习和研究使用请于24小时内删除。使用本项目所产生的任何后果由使用者自行承担。在使用本项目之前，请确保您已充分了解相关法律法规，并确保您的行为符合所在国家或地区的法律要求。未经授权的情况下，请勿将本项目用于商业用途或其他非法用途。转载使用请标明出处。

</details>
