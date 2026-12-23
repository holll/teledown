# teledown-go

[`teledown`](https://github.com/hollc/teledown)（Python + Telethon）的 Go 版本，基于 [`gotd/td`](https://github.com/gotd/td)。

当前只实现 **下载** 与 **上传** 两个命令，其余功能（`refresh` / `print` / `sign` / `monit`）未移植。

## 与 Python 版的差异

### 行为差异（迁移时需要注意）

| 项 | 说明 |
|---|---|
| 会话文件 | `<账号标识>.teledown.sqlite3`：Go 专用，首次升级须重新登录；旧会话文件不会被导入或修改 |
| 数字 ID 解析 | 会先查持久化的 peer 缓存，未命中才扫一次会话列表拿 `access_hash`；账号未加入该会话则无法解析 |
| `--range` | 支持 `100` 与 `=100` 单选；`100..200` 包含两个端点，与 Python v1.2.3 一致 |
| `--prefix ""` | 视为「全部匹配」（等价 Python 的 `--prefix` 不传）；Python 版传空串会导致全部不匹配。Windows 下与 Python 的 `fnmatch` 一样**忽略大小写**（`*.MP4` 能匹配 `a.mp4`），其它平台区分大小写 |
| `--proxy` 写法 | 认 `socks5://`、`socks5h://` 与不带 scheme 的 `host:port`；**不写端口时补 1080**（`proxy.FromURL` 的默认值，与 Python 的 python-socks 一致）。Python 版走 `python_socks`，两者都支持 `user:pass@` |
| 下载顺序 | 所有 `--range` 写法均按消息 ID 升序处理；历史接口按倒序分页，因此 Go 版先收集指定范围内的消息再开始下载 |
| 视频缩略图 | **已实现**，改用 ffmpeg 抽首帧（Python 版是 moviepy + Pillow）。缩略图最大宽 320px，小于该宽度不放大；ffmpeg 缺失或抽帧失败时只提示不阻断上传 |
| 发送者过滤 | Python 版的 `-user` 参数未移植 |
| Emoji 处理 | 只覆盖常见 Unicode 区段，与 Python 的 `demoji` 全量表情表相比是近似实现 |
| 下载扩展名 | 优先保留消息里的原文件名；无原名时，用不区分大小写、忽略参数的 MIME 映射推导后缀，未收录的退回 `.bin`。Python 版的 `mimetypes.guess_extension` 覆盖更广 |
| 上传类型判定 | 用 Go 标准库识别文件头（最多读前 512 字节）；可辨识的类型优先于扩展名，纯文本和 ZIP 等共用文件头时保留适用的扩展名类型。无法识别时按扩展名回退；WebM 与 Matroska 依赖后缀区分。不依赖 libmagic，覆盖范围也不等同于 Python 版 |

### 能力增强

| 项 | 说明 |
|---|---|
| CDN 下载 | 非续传路径对用户账号自动开启 CDN 重定向，建连失败会回退到主 DC 再试一次；机器人账号不使用 CDN。默认启用的完整文档续传走主 DC；可用 `--resume=false` 切回非续传路径 |
| 分片并发 | 下载自适应窗口从最多 4 路起步，普通账号和机器人默认上限 4，确认是 Premium 时默认上限 8；`-threads` 优先。上传默认仍为 4 路 |
| 分片校验 | `WithVerify(true)` 启用分片哈希校验，可发现 CDN 边缘节点返回的损坏数据 |
| 上传大小预检 | 按普通账号（含机器人）和 Premium 的 Telegram 配置选择分片并检查上限；配置不可用时分别按 2000 / 4000 MiB 预检。超限文件在生成缩略图和上传分片前拒绝，目录上传继续处理其他文件 |
| 视频属性 | 有 `ffprobe` 时自动读取时长与分辨率，上传后支持边下边播；无 `ffprobe` 则按普通文件上传并给出提示 |
| 视频缩略图 | 有 `ffmpeg` 时抽首帧作为缩略图上传，接收端列表里能直接看到画面 |
| 进度显示 | 进行中一行原地刷新，含百分比、字节数、速度、**已用 / 剩余时间**；单个文件结束后换成一条汇总行（大小、用时、平均速度）**保留在终端里**，一批文件跑完可以回看每个文件的耗时。输出被重定向（非终端）时只留汇总行，不写控制字符 |

## 用法

复用 Python 版的 `.env`（键不区分大小写：`api_id` / `api_hash` / `phone` / `bot_token` / `save_path` / `proxy`，另支持可选的 `password`）。

```bash
# 查看当前账号登录状态（首次运行会要求输入验证码）
teledown-go info

# 下载：频道全部媒体
teledown-go download -id 1234567890

# 下载：只下 ID 大于 500 的消息中、文件名匹配 *.mp4 的
teledown-go download -id @somechannel --range ">500" --prefix "*.mp4;*.mkv"

# 下载：指定区间
teledown-go download -id 1234567890 --range "100..200"

# 上传：单个文件到收藏夹
teledown-go upload -path ./movie.mp4

# 上传：整个目录到频道，带标签，上传后删除源文件
teledown-go upload -id 1234567890 -path ./videos -at 电影 -dau Y

# 走 SOCKS5 代理
teledown-go download -id 1234567890 --proxy socks5://127.0.0.1:7890
```

### `-id` 支持的写法

`download -id` 也接受 `https://t.me/c/<频道ID>/<消息ID>` 或省略 `https://` 的私有消息链接。默认只下载链接指向的消息；显式提供 `--range` 时，以指定范围为准。登录账号必须有权访问该频道。

Telegram 的 ID 有自己的编码约定（与 TDLib 一致），本工具按这套约定识别类型：

| 写法 | 含义 | 解析方式 |
|---|---|---|
| `-1001965235618` | 频道 / 超级群（私密频道会带 `-100` 前缀） | 直接按频道解析 |
| `1965235618` | 不带前缀的数字（通常也是频道） | 按频道 → 群 → 用户依次尝试 |
| `-1234567890` | 基础群（负号 + 群 ID） | 直接按群解析（`messages.getChats` 不需要 access_hash） |
| `@频道用户名` / `t.me/xxx` | 用户名或链接 | `contacts.resolveUsername` 等 |
| `me` | 收藏夹 | 直接使用自身 peer |

注意 `-1001965235618` 与 `1965235618` 是**同一个频道**，二者归一后是同一个 ID，共享同一条 peer 缓存。

基础群的负号形式**不带** `-100`（`-100` 专用于频道/超级群），所以两类不会混淆。ID 的归一用的是 gotd `constant.TDLibPeerID` 的算术编码（频道 = `-1000000000000 - p`），而不是剥字符串前缀——后者在 12 位频道 ID（如 `-1997852516352`）上会算错。

### info 命令

用来确认「配置对不对、账号有没有登录成功」。输出示例：

```
-----****************-----
登录方式: 手机号 +8613800138000
Name: someusername
ID: 123456789
Bot: 否
DC: 5
会话文件: 7945bd83237335e5.teledown.sqlite3
-----login successful-----
```

要点：

- 会话文件已存在时直接复用，不会重复登录；不存在时会提示输入验证码，走完流程就写成新会话。
- 从旧版 Go 升级需要重新登录一次。旧 `.session`、`.gotd.json`、`.peers.json` 不读取、不修改。
- 未设置用户名时 `Name` 回退显示「名+姓」。
- 登录失败会打印具体原因并以退出码 1 结束，方便脚本判断。
- **有 60 秒总时限**：gotd 在连不上时会持续重连，不加限制会让自检无限等待。超时提示 `操作超时（1m0s），请检查网络与代理是否可用`。`download` / `upload` 不设总时限。
- 与 Python 版的差异：Python 版每次运行都会自动打印登录信息（`main.py` 的 `show_info`），Go 版改成了显式的 `info` 命令，避免下载/上传时输出被干扰。

### 手机号验证码

- 登录前先看终端里 Telegram 返回的投递渠道。若显示站内通知，请在同一账号已登录的客户端打开官方「Telegram」对话，不要等短信；若显示短信，验证码也可能是单词或短语。
- CLI 支持站内、短信和电话播报码。若服务端要求邮箱验证、先设置邮箱、Firebase 短信验证、Fragment 或拨入电话验证，CLI 不会继续要求输入普通验证码；请改用 `teledown-go info --qr`，或在官方客户端完成所需验证。
- 终端显示的重发渠道和等待时间是服务端提示，不是输入倒计时。程序不会自动重发验证码；若发码被限流，应等服务端要求的时间，不要反复运行。已有会话无需删除。

### 扫码登录

```powershell
teledown-go info --qr
```

- `.env` 仍需填写 `api_id`、`api_hash` 和带国际区号的 `phone`；机器人账号不支持扫码。
- 使用该账号已登录的手机 Telegram，打开「设置 → 设备 → 连接桌面设备」，扫描终端中最新的二维码并确认。二维码到期后会刷新，整条命令最多运行 3 分钟。不要重定向终端输出或分享二维码。
- 如果启用了两步验证，仍需在终端不回显地输入密码（或使用配置中的 `password`），不要重定向 stdin。扫码账号和 `phone` 一致才保存会话，之后 `info`、`download` 和 `upload` 都能直接复用。

### 两步验证（2FA）

账号开启两步验证时，服务端在验证码之后会再要求密码。此时：

- `.env` 里配了 `password` → 直接用配置的值；
- 没配 → 提示 `该账号启用了两步验证，请输入密码（不回显）`，输入时不显示字符；
- 密码错误 → 提示 `两步验证密码不正确：请检查 .env 里 password 的值`。

登录成功后密码不需要再输（会话里已带授权）。想避免每次交互可以直接写进 `.env`（该文件已在 `.gitignore` 中）：

### 验证码与条款/注册

CLI 在提交验证码前核对服务端声明的位数，不符则重新提示。终端里的验证码和两步验证密码不回显，可用 `Ctrl+C` 取消；如果 `info` 超时，也不会继续等待输入。

条款确认与注册新账号则通过 [`gotd/contrib`](https://github.com/gotd/contrib) 的 `NoSignUp()` **明确拒绝**：

- 服务端要求接受条款 → 直接报错，不代用户接受；
- 服务端要求注册新账号（手机号写错、或该号没注册过）→ 提示 `该手机号在 Telegram 上没有可用账号…请确认 .env 里的 phone 是否正确`。

本工具只登录已有账号，不会把号码带着走注册流程。

### AUTH_RESTART

服务端要求重新走登录流程时，CLI 会停止本次尝试，不会自动重新发码。按提示稍后再试，或对用户账号使用 `info --qr`。不要为这条错误删除已有会话。

`--range` 支持的写法（所有模式按消息 ID 升序）：

| 写法 | 含义 |
|---|---|
| `>100` | 消息 ID 大于 100 |
| `<100` | 消息 ID 小于 100 |
| `100` / `=100` | 单条消息 |
| `1,2,3` | 多条消息 |
| `10..200` | 闭区间，包含消息 ID 10 和 200，按 ID 从小到大下载；旧写法 `s10s200` 不再支持 |
| 省略（默认 `>0`） | 全部消息 |

显式指定的消息 ID 如果不存在、不可读或不是普通消息，程序会先处理能读取的消息，再列出缺失 ID 并以非零状态退出。`--prefix` 通配符和 `-threads`（1–64）在登录前检查。

### 按日期过滤

`--since` / `--until` 按消息的发送时间（本地时区）筛选，可与 `--range` 叠加使用：

```powershell
# 只下载 2026-09-01 及之后的消息
teledown-go download -id 1234567890 --since 2026-09-01

# 只下载 2026-09 整月
teledown-go download -id 1234567890 --since 2026-09-01 --until 2026-09-30
```

| 写法 | 含义 |
|---|---|
| `2026-09-01` | 按天。`--since` 从当天 00:00:00 起，`--until` 到当天 23:59:59 止（两端都含当天） |
| `2026-09-01 12:30` | 精确到分；也接受 `2026-09-01T12:30` 与 `2026/09/01` 写法 |

所有范围都按消息 ID 从小到大下载，例如 `--range 90,81,85` 会按 `81 → 85 → 90` 处理。历史范围会先拉取匹配的消息，再开始下载文件；拉取时遇到早于 `--since` 的消息会停止翻页。

### 下载目录结构

新下载的媒体直接保存到频道目录，不再按月份分层：

```
<save_path>/<频道标题>-<频道ID>/<文件名>
# 例：./downloads/这个群-12345678/1.jpg
```

旧月份目录不会自动迁移，判断文件是否已下载时只检查新路径。按 `Ctrl+C` 会中止当前任务，已完成的文件保留。已知大小的完整文档默认保留可用断点，重跑同一命令即可校验并续传。旧脚本里的 `--resume` 仍然有效；用 `--resume=false` 可关闭本次续传，失败或取消时清理本次临时文件，但不会删除此前保留的断点。照片和缩略图仍不续传，失败或取消时清理临时文件。

Windows 和 Linux 会在请求已知大小文件的数据分片前预分配磁盘空间；续传先校验已有断点，再为剩余下载预留空间。磁盘空间或配额不足时会提前报错；系统或文件系统不支持预分配时，会提示并继续下载。正常取消或失败时，续传会释放未列入断点的尾部空间；若进程被强制终止，预留空间可能保留到下次续传时重新校验和截断。

## 依赖

| 模块 | 用途 |
|---|---|
| `github.com/gotd/td` | Telegram 客户端本体：登录、RPC、下载/上传、`peers.Storage`、`query` 迭代器 |
| `github.com/gotd/contrib` | `auth` + `auth/terminal`（验证码读取与位数校验；条款/注册用其 `NoSignUp` 拒绝）、`middleware/floodwait`（限流等待与重试）。只用到这几个包，没有引入它面向 bbolt/redis/pebble 的后端依赖 |
| `golang.org/x/net/proxy` | SOCKS5 拨号（`proxy.FromURL` 负责解析代理地址） |
| `golang.org/x/term` | 两步验证密码的不回显输入 |
| `golang.org/x/text` | 交互提示的中文词条（补在 contrib 自带的英文 catalog 上） |
| `modernc.org/sqlite` | 会话库的 SQLite 驱动。选它是因为**纯 Go、不带 cgo**，`GOOS=linux/… go build` 的交叉编译不受影响（`mattn/go-sqlite3` 需要目标平台的 C 工具链） |

刻意保留自写、不换库的部分（都核对过现成实现）：

- **扩展名映射表**：stdlib 的 `mime.ExtensionsByType` 对 Telegram 下发的 MIME 会返回空或错值（`application/x-subrip` → 空、`application/epub+zip` → `.msepub`、`video/mp4` → `.m4v .mp4 .mp4v` 需猜顺序），不如按 Telegram 的写法显式列；
- **emoji 判定**：只覆盖常见区段，与 Python 的 `demoji` 全量表情表相比是近似实现（换库需新增依赖，收益是缩小差异）；
- **进度条**：gotd 只定义 `uploader.Progress` 接口，不带终端渲染；
- **会话与 peer 持久化**：gotd 只有 `InmemoryStorage` 与 `FileSessionStorage`（一个 JSON 文件、只存 auth key 与 DC）；`contrib/storage` 是另一套抽象（面向 bbolt/pebble/redis），不实现 `peers.Storage`；
- **`--range` 语法、文件名规则、重名处理**：与 Python 版逐字对拍，没有库能保证等价（见 `parity_test.go`）。

## 构建

```bash
go build -o teledown-go.exe .

# 交叉编译（无需目标平台工具链）
GOOS=linux GOARCH=amd64 go build -o teledown-go .
GOOS=darwin GOARCH=arm64 go build -o teledown-go .
```

要求 Go 1.25 及以上（`go.mod` 固定在 1.25，依赖已钉到与之兼容的版本，不会触发工具链自动升级）。

Windows 上也可以直接用 `build.bat`，它会先把 `go vet` 跑一遍再出包：

```
build.bat                        # 默认出 windows/amd64 + linux/amd64，落在 dist\
build.bat clean nopause          # 先清 dist\ 里旧的产物，结束不按任意键
build.bat --targets=darwin/arm64,linux/arm64 --no-upx
```

要点：

- 产物名带平台后缀（`dist\teledown-go-windows-x86_64.exe`），同时写出 `dist\version.txt` 并复制一份 `.env.example`；
- 构建时强制 `CGO_ENABLED=0`（会话库用的是纯 Go 的 SQLite 驱动，交叉编译不需要 C 工具链）、`-trimpath -ldflags "-s -w"`；
- 本机装有 [UPX](https://upx.github.io/) 时自动压缩（约 27%，20MB → 5.5MB），`--no-upx` 可关掉；
- `git` 不在或没有 tag 时版本号回退成 `0.0.0` / `unknown`，不影响出包。

## 测试

```bash
go test ./...
```

覆盖范围：文件名规则、`--range` 解析、重名文件处理、通配符匹配（含 Windows 下的大小写折叠）、`.env` 解析、SOCKS5 地址解析（含不写 scheme/端口的形式）、会话库（完整 payload 往返、版本与格式校验、peer 缓存读写、旧文件保留）、图片尺寸选择（含 `PhotoSizeProgressive`）、JPEG 校验、验证码位数校验与中文提示、上传进度的并发回调。

涉及并发的用例建议带 `-race` 跑：`go test -race ./...`。缩略图相关用例需要本机装有 ffmpeg，没装会自动跳过。

其中 `parity_test.go` 用 Python 版原函数的实际输出作为基准做跨语言对拍，确保 `shorten` 与通配符行为一致；两处刻意的行为差异在测试里注明。

建议在另一台有足够内存的 **Linux / Windows amd64** 设备分别验证（Go 1.25 或更高）：

```sh
go mod verify
go test ./...
go vet ./...
go build -trimpath -o teledown-go .
./teledown-go --help
```

Windows 将最后两行替换为 `go build -trimpath -o teledown-go.exe .` 和 `.\teledown-go.exe --help`。有可用的 CGO 工具链时再跑 `go test -race ./...`。随后在测试频道用本人账号验证：首次 `info` 登录、第二次复用新库且旧文件不变；对已知内容的大文档执行 `download --transfer-stats`，中断后重跑并比较最终 SHA-256；用 `--resume=false` 和照片验证非续传路径，再用普通/会员账号及上传到 `me` 验证并发选项和失败时不删源文件。

## 限流（FLOOD_WAIT 等）

gotd 默认不处理 `FLOOD_WAIT`，会直接把 `rpc error code 420: FLOOD_WAIT (19)` 抛出来。而 Telegram 的等待时长会**因为立即重试而递增**（19 → 20 → …），越急越久。

等待与重试的骨架用 [`gotd/contrib/middleware/floodwait`](https://github.com/gotd/contrib) 的 `SimpleWaiter`，它比 `tgerr.AsFloodWait` 认得更全，并按 TDLib 的做法把时长夹到 `[1s, 14d]`：

| 错误 | 说明 |
|---|---|
| `FLOOD_WAIT` / `FLOOD_PREMIUM_WAIT` (420) | 同一方法的限流，本工具会打印中文提示并等满再重试 |
| `SLOWMODE_WAIT` (420) | 慢速模式群组里发言过快 |
| `2FA_CONFIRM_WAIT` (420) | 两步验证重置等待期 |
| `FLOOD_TEST_PHONE_WAIT` / `FLOOD_SKIP_FAILED_WAIT` (420) | 测试号码 / 无参数的短等待 |
| `WORKER_BUSY_TOO_LONG_RETRY` (500) | 服务端瞬时繁忙 |

策略部分（保留中文提示）在本工具里，行为与 Python 版一致：

- 遇到 `FLOOD_WAIT` / `FLOOD_PREMIUM_WAIT` 时自动等待服务端要求的时间后重试；同一轮共享冷却只在 stderr 提示一次，例如 `触发限流，等待至少 20s 后自动重试（单个请求最多重试 3 次）`；
- `FLOOD_PREMIUM_WAIT` 是针对免费账号的传输速率限制；若它在同轮普通限流提示后才出现，会补充一次原因。Premium 也可能收到普通 `FLOOD_WAIT`，不会跳过等待。会员下载的 8 路只是本地并发上限，不保证提速倍数；身份查询失败则按普通账号下载；
- 同一客户端内，普通上传分片（包括缩略图）和大文件分片共用冷却；不阻塞下载请求或消息提交。这是本地等待策略，不是服务端的固定配额；
- 同一套等待策略也用于 CDN 分片请求。每个请求最多因限流重试 3 次；达到上限时停止，不会自动改走主 DC 继续请求；
- 要求的等待超过 10 分钟（与 Python 版的 `FLOOD_SLEEP_THRESHOLD` 一致）时不再硬等，直接报错说明需要等多久。

`download` / `upload` 可加 `--transfer-stats`，在 stderr 汇总采样到的下载调度窗口、下载重试及主 DC 回退、上传同分片重试、媒体提交失败和各类限流。等待统计是已接受的服务端等待要求之和，不等于实际耗时；不自动开启额外的自适应请求节奏策略。

遇到限流时**不要连续重跑命令**——每次立即重试都会让服务端把等待时间往上加。

## 会话存储（SQLite）

会话文件为 `<账号标识>.teledown.sqlite3`（账号标识仍使用 MD5 前 16 位）。SQLite 写入格式标识和 schema 版本，原样保存 gotd 的会话数据（含凭据和各 DC 状态），以及独立的 peer 缓存。Go 版不再兼容 Telethon 数据库或 StringSession，也不会自动导入旧 JSON；重新登录一次即可，原有文件可留作旧版使用。

Unix 会话文件为 `0600`，Windows 使用目录继承的 ACL；请在只有自己能访问的目录运行。整个数据库以及 SQLite 临时边车文件都可能含敏感信息，不要共享或提交。

### peer 解析与缓存（`peers.Storage`）

`-id 1234567890` 这类数字 ID 必须先拿到 `access_hash` 才能调用接口。gotd 的认证会话与 peer 缓存是不同的接口。

因此本工具实现了 gotd 的 **`peers.Storage` 接口**（与上面的会话存储是同一个对象），持久化 peer 的 access_hash，解析交给 gotd 的 **`peers.Manager`**：

工作方式：

1. `Resolve` 按数字 ID 交给 `Manager.ResolveChannelID`：命中存储时只需一次 `channels.getChannels`；
2. 未命中（返回 `PeerNotFoundError`）时才扫描会话列表，并通过 `Manager.Apply` 把拿到的实体**写回存储**——这一步由 gotd 负责，会自动跳过 min 实体（无有效 access_hash 的瘦实体），避免污染缓存；
3. 之后同一个 ID 直接命中，不再碰 `messages.getDialogs`（Telegram 限流最严的接口之一）；
4. 用 `-id @用户名` 解析出的实体同样经 `Manager` 写入存储，后续用数字 ID 调用也能命中；
5. 凭据失效（`CHANNEL_INVALID` / `CHANNEL_PRIVATE`）时清除该条本地缓存并提示重新运行。

扫描本身也做了收敛：命中目标立即停止翻页；翻页游标不前进时立即终止（避免重复请求同一页——这是之前的限流诱因）。

## 已知限制

- 贴纸会跳过（与 Python 版一致），但**网页预览**等其他媒体类型同样跳过。
- 多文件顺序上传，拒绝空文件。每个文件分别报告发送成功、失败、发送结果未知或未开始；收到超时或断线等不确定结果时，请先到目标频道确认，再只重跑确认未发送的文件，避免重复发布。当前不保存跨进程上传分片状态。
- `-dau Y` 仅在 Telegram 确认发送后尝试删除经核验的源文件，不删除上传目录。若源路径被替换，不删除替换文件；程序会尝试安全恢复已隔离的文件，否则报告保留位置。
- 下载引用过期或失效时，会重新读取原消息；仅当媒体身份和文件大小仍匹配时才用新引用重试。已知大小的完整文档可在本地结束 EOF 探测，图片仍按远端结果判断 EOF。发布前检查实际写入范围，避免把预分配留下的空洞当成下载成功。
- 默认续传仅对已知大小的完整文档生效，要求系统支持断点状态的独占锁，否则可用 `--resume=false` 下载。续传在目标目录保存 `.teledown-*.resume` 记录和对应 `.resume-part` 文件；重跑同一下载时先通过主 DC 获取哈希，验证已写的连续前缀，再从对齐后的字节位置续传。成功后会清理这两个文件；不再续传时，可在确认没有下载进程使用它们后手动清理。照片、缩略图与上传不支持跨进程续传。
- 上传视频依赖外部 `ffprobe` 与 `ffmpeg`：无法读取时长或尺寸时按普通文件发送；只缺 `ffmpeg` 时仍保留视频属性。目录上传跳过符号链接和其他非普通文件。
- 下载开始前检查目标文件系统是否支持硬链接；完成后用硬链接发布，避免覆盖同名文件。只有 `.teledown-*.media-v1` 记录匹配 Telegram 媒体、且本地 SHA-256 一致才会跳过；旧文件、同名碰撞及校验不符的文件均保留，新文件使用带序号的名称。发布及命中记录时会额外读取本地文件计算哈希。
- 下载目录和首次创建 Go 会话库的目录均需支持硬链接（例如 NTFS 或 ext4，不支持 FAT/exFAT）；会话库完成初始化后才发布到最终路径。
- 缩略图固定取第 0 帧；Python 版同样取第 0 帧，行为一致。
- `.env` 里的 `ALIAS`（频道显示名）**尚未解析**，下载目录名一律用 Telegram 返回的频道标题。

## 目录结构

层级与 Python 版对齐，便于两版对照维护：

| Go 文件 | 对应的 Python 版 | 职责 |
|---|---|---|
| `main.go` | `main.py` | CLI 解析、命令分发、客户端生命周期 |
| `config.go` | `main.py` 的 `load_config` / `prepare_proxy` | `.env` 读取 |
| `client.go` | `main.py` 的客户端构建与登录 | 客户端、SOCKS5 拨号、登录 |
| `tools/down_file.go` | `tools/down_file.py` | 下载流程 |
| `tools/upload_file.go` | `tools/upload_file.py` | 上传流程、ffprobe 视频属性 |
| `tools/tqdm.go` | `tools/tqdm.py` | 进度显示 |
| `tools/tool.go` | `tools/tool.py`（通用部分） | 文件名规则、标题清洗、通配符、会话标识（md5 前 16 位） |
| `tools/peer.go` | `tools/tool.py`（`get_chat_id` / `get_chat_title` / `parse_user_ids`） | 频道解析（基于 gotd `peers.Manager`） |
| `tools/sessionstore.go` | — | 独立 Go SQLite：实现 gotd 的 `session.Storage` 与 `peers.Storage` |
| `tools/message.go` | `tools/tool.py`（`get_history_message`） | `--range` 解析与消息遍历 |
| `tools/media.go` | `tools/tool.py`（`get_file_id` / `get_file_name`） | 媒体信息提取、file_reference 刷新 |
| `tools/thumbnail.go` | `tools/tool.py`（`get_thumb`） | 视频首帧抽图 |

说明：

- `down_file` / `upload_file` / `tqdm` / `tool` 四个文件名与 Python 版一一对应。
- Python 版把工具函数集中在 287 行的 `tools/tool.py` 里，Go 版按关注点拆成 `tool` / `peer` / `message` / `media` / `thumbnail` 五个文件，找起来更直接；每个文件顶部都标注了它对应 Python 版的哪部分。
- Python 版的 `tools/monit.py` 与 `tools/sign.py`（监控、签到）在 Go 版**尚未实现**，因此没有对应文件。
