# Cubeloom

[![CI](https://github.com/xiaopi668/cubeloom/actions/workflows/ci.yml/badge.svg)](https://github.com/xiaopi668/cubeloom/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue.svg?logo=gnu)](LICENSE)
[![Node](https://img.shields.io/badge/node-%E2%89%A520-informational.svg?logo=nodedotjs&logoColor=white)](.github/workflows/ci.yml)

> WebSocket based Minecraft Bedrock structure generator —— 把方块织成建筑。

在电脑或手机上跑一个本地服务，游戏里 `/connect ws://127.0.0.1:11451` 连上去（国际基岩版，网易版见下文），
然后由它**替你一块一块地放方块**：既可以导入现成建筑文件，也可以用代码现场"算"出形状。

```
git clone https://github.com/xiaopi668/cubeloom.git && cd cubeloom
npm install
npm run admin              # 网页控制台 http://127.0.0.1:11452
npm run ws                 # 只跑 WS 服务（11451）
npm run cli                # 终端交互版
```

> 尚未发布到 npm（`package.json` 里没有 `bin` 入口），请用仓库内脚本启动。

许可证：**AGPL-3.0-or-later**。见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。版本变更见 [CHANGELOG.md](CHANGELOG.md)。

---

## 能做什么

| 能力 | 说明 |
|---|---|
| **结构导入** | `.mcstructure` / `.bdx` / `.vt` / `.litematic` / `.schem` / `.schematic` / `.nbt` → 方块；`.mcworld` / `.zip` 自动取包内结构；带回读校验与自动补建 |
| **体素几何** | 聊天栏发 `-<代码>` 执行 JavaScript，用 `sphere` / `circle` / `torus` / `lsystem` / 参数方程 / 海龟绘图直接生成建筑 |
| **音乐盒** | MIDI 文件 → 游戏内 `note.*` 音符盒音色播放，支持鼓通道与变速 |
| **像素画 / 像素字** | 上传图片或输入文本 → 方块画 |
| **网易版接入** | 账号登录（x19 + 可选 PE 双通道）→ 租赁服 / 联机大厅 / 山头服 / **本地联机房间号** 四种进服方式，经机器人事件桥（协议基线 MCBE 1.21.130 / 898）驱动原版指令 |
| **联机组件** | 房间绑了联机专区组件时（网易回 `501`）报出组件 ID，面板「领取组件」手动领取，不自动发购买请求 |
| **损坏修补** | 结构文件损坏时自动修补，导入失败可重试补建 |

## 快速开始

需要 Node.js ≥ 20。

```bash
git clone https://github.com/xiaopi668/cubeloom.git
cd cubeloom
npm install
npm run admin          # 打开 http://127.0.0.1:11452
```

游戏内：

```
/connect ws://127.0.0.1:11451
--help                  # 查看命令
-pos()                  # 记录当前位置作为原点
-plot(sphere(3,0))      # 生成半径 3 的球（默认铁块）
```

Windows 用户可以直接双击 `start.bat`，macOS/Linux 用 `./start.sh`。

## 游戏内命令

| 命令 | 作用 |
|---|---|
| `-<代码>` | 执行 JavaScript，`plot(...)` 落方块 |
| `--help` | 帮助 |
| `--login <令牌>` | 外部连接验证（令牌见启动日志） |
| `--stop` | 断开连接（世界不受影响） |

体素几何 API（来自 [VoxelGeometry](https://github.com/CAIMEOX/VoxelGeometry)）：

```js
plot(sphere(5, 4))                                  // 球壳
plot(circle(5, 4))                                  // 圆环
plot(simple_equation("x*x+y*y+z*z<=5", -5, 5, 1))   // 不等式 → 实体
plot(simple_parametric("5*Math.cos(t)", "0", "10*Math.sin(t)", ["t", 0, Math.PI*2, 0.1]))
const t = new Turtle2D(); t.forward(10); plot(t.getTrack())
lsystem("X", { X: "XFYFX+F+YFXFY-F-XFXFY", Y: "YFXFY-F-XFXFY+F+YFXFY" }, 5)
```

变换器：`scale` / `move` / `swap` / `pipe` / `embed` / `diffusion` / `array_gen`。

## 手机上用

`/connect`（别名 `/wsserver`）是基岩版客户端自带的命令，手机版一样能用，但有两条硬要求：
**世界要开作弊**（单机），或者**你在服务器里是管理员**（权限等级 2）；另外它不能写进命令方块。

### 方式一：电脑跑服务，手机连（最常用）

1. 电脑上启动服务：

   ```bash
   npm run admin        # 面板 + WS 一起（WS 在 11451）
   # 或者只起 WS
   npm run ws
   ```

   启动日志里记下两行：

   ```
   WS 服务已启动：ws://[::]:11451
   外部连接令牌：xxxxxxxxxxxx
   ```

2. 查电脑的局域网 IP：

   | 系统 | 命令 |
   |---|---|
   | Windows | `ipconfig` → 看「IPv4 地址」 |
   | macOS | `ipconfig getifaddr en0` |
   | Linux | `ip addr show` → 找 `192.168.x.x` 或 `10.x.x.x` |

3. 手机和电脑连**同一个 Wi-Fi**。访客网络、AP 隔离、公司网络常常互相 ping 不通，先排除这些。

4. 手机进游戏，在聊天栏：

   ```
   /connect ws://192.168.1.23:11451
   --login xxxxxxxxxxxx          # 非本机连接必须先验证
   -pos()                        # 把当前位置记为原点
   -plot(sphere(3,0))            # 放一个半径 3 的球
   ```

   令牌就是启动日志里那串；想固定下来：`FB_LOCAL_TOKEN=mysecret npm run ws`。

5. 连不上先看防火墙：

   - Windows 首次启动会弹「是否允许 Node.js 访问网络」，必须勾**专用网络**；没弹出来就手动放行：
     ```powershell
     netsh advfirewall firewall add rule name="Cubeloom WS" dir=in action=allow protocol=TCP localport=11451
     ```
   - Linux：`sudo ufw allow 11451/tcp`（firewalld 用 `firewall-cmd --add-port=11451/tcp`）

6. 手机浏览器也想看管理面板？面板默认只听 `127.0.0.1`，手机打不开，要显式放开：

   ```bash
   npm run set-password                     # 先设口令（写 admin/auth.json，scrypt 哈希）
   FB_ADMIN_HOST=0.0.0.0 npm run admin      # Linux / macOS
   # Windows cmd:        set FB_ADMIN_HOST=0.0.0.0 && npm run admin
   # Windows PowerShell: $env:FB_ADMIN_HOST="0.0.0.0"; npm run admin
   ```

   然后手机浏览器开 `http://192.168.1.23:11452`，用刚设的口令登录（防火墙同样要放行 11452）。

   > 面板里有「执行沙箱代码」入口，绑到 `0.0.0.0` 又不设口令，等于把电脑的代码执行权交给整个局域网。
   > 启动时如果检测到这种情况，控制台会打警告。

### 方式二：手机自己跑服务（Termux / Android）

```bash
pkg install nodejs git
git clone https://github.com/xiaopi668/cubeloom.git
cd cubeloom
npm install
FB_NO_OPEN=1 npm run admin     # 面板 + WS 一起起；只要 WS 就换成 npm run ws（面板不会起）
```

同一台手机上进游戏：`/connect ws://127.0.0.1:11451`（回环连接免验证），浏览器开 `http://127.0.0.1:11452` 看面板。

- 先执行 `termux-wake-lock`，否则息屏后进程会被系统杀掉
- 十万级方块的导入在手机上会明显发热、变慢，建议先用小结构试水
- Termux 里的 `npm install` 需要 Node ≥ 20，`pkg install nodejs` 通常就够

### 手机连不上的排查顺序

| 现象 | 先查 | 处理 |
|---|---|---|
| 一直「正在连接」 | 手机能否 ping 通电脑 IP；端口是否被防火墙拦 | 放行 11451；关掉访客网络/AP 隔离 |
| 连上后 `-` 命令没反应 | 有没有先发 `--login <令牌>` | 发令牌；**注意令牌区分大小写** |
| 聊天栏没有 `/connect` | 世界没开作弊 / 不是管理员 | 世界设置里开「作弊」，或让服主给你 OP |
| 面板打不开 | 面板默认只绑 `127.0.0.1` | 按上面方式一第 6 步放开并设口令 |
| 连接后被踢、提示版本不符 | 客户端版本太新/太旧 | 用 `FB_WS_VERSION` 调整协议版本后重启 |

## 网易版（租赁服 / 联机大厅 / 山头服 / 本地联机）

网易版客户端用不了 `/connect`，所以走另一条路：**机器人以玩家身份进服**，Cubeloom 把算好的指令经事件桥交给机器人执行。

```
结构文件 ──HTTP──> netease-service.ts (11454) ──TCP 17999──> 机器人事件桥 ──RakNet──> 网易租赁服
                          ▲
                   admin-server 反代 /api/netease/*
```

### 前提

| 项 | 要求 |
|---|---|
| 机器人本体 | **仓库自带** NTvector 官方包（[vendor/ntvector](vendor/ntvector/)，MIT）+ Cubeloom 桥插件，`npm run setup:netease-bot` 一键解压 |
| 机器人账号 | 面板里直接填**网易账号 + 密码**（或短信验证码）和**房间号**；账号必须是目标服的 **OP**，或服务器开启作弊（租赁服/山头服） |
| 运行平台 | Windows 原生 `Program.exe`；Linux / macOS 用 `npm run build:engine` 编原生引擎（不再依赖 Wine，未构建时才回退 Wine）；Android 用 `libcubeloom_engine.so` + Chaquopy Python 3.12 |
| 协议基线 | MCBE 1.21.130 / 协议 898，可用 `FB_NETEASE_PROTOCOL` 覆盖（基线常量见 `src/netease-protocol.ts`） |

### 各平台怎么跑引擎

| 平台 | 网易引擎 | 登录助手 | 说明 |
|---|---|---|---|
| Windows | 原生 Program.exe | `x19login.exe` | 安装包内置，直接进服 |
| Linux | **原生 `Program`（不用 Wine）** | `x19login`（linux） | `npm run build:engine` 本地编译；CI 打 AppImage 时会自动构建。没构建原生引擎时才回退 Wine |
| macOS | **原生 `Program`（不用 Wine）** | `x19login`（darwin） | `npm run build:engine` 用随包 Python 3.12 构建；CI 的 dmg 会自动带上。未构建时才回退 Wine/CrossOver |
| Android | **原生 `libcubeloom_engine.so`**（arm64/x86_64） | `libx19login.so`（Go/NDK） | APK 内置 Chaquopy Python 3.12 + 引擎；`npm run build:engine:android` 构建。仍保留远程模式 |

Linux/macOS 的引擎检测结果会显示在面板「网易账号 / 房间」下面；有原生 `Program` 时显示 `native`，没有时才回退 Wine。APK 的远程模式不受宿主平台限制，宿主可以是 Windows、Linux 或 macOS。

Wine 相关环境变量：

```bash
FB_WINE=/path/to/wine          # 指定 wine 可执行文件（默认自动找 wine / wine64 / macOS 常见路径）
WINEPREFIX=~/.wine-cubeloom    # 隔离的 Wine 前缀（首次会初始化，约 300–400 MB）
FB_NETEASE_NO_WINE=1           # 禁用 Wine（例如你想手动用 CrossOver 启动）
```

首次运行 Wine 会初始化前缀；引擎不需要 .NET/Gecko，已经用 `WINEDLLOVERRIDES=mscoree,mshtml=` 抑制安装弹窗。

### 账号 + 房间（推荐，不用再导 mc.cfg）

```bash
npm run setup:netease-bot     # 1. 解压引擎、安装桥插件、生成桥 token
npm run admin                 # 2. 打开面板 →「网易版」页
```

面板里：

1. 选一种登录方式：

   | 方式 | 怎么填 | 说明 |
   |---|---|---|
   | 网易官服 | 网易邮箱 / 手机号 + 密码（或短信验证码） | 风控要求时按提示填短信验证码 / 发上行短信 |
   | 4399 渠道 | 展开「4399 账号 / Cookie 登录」，填 4399 账号 + 密码 | 需要验证码时面板会显示图片，填完再点一次「4399 登录」；登录成功后自动换算成网易 sauth（`login_channel=4399pc`） |
   | Cookie | 同一区域粘贴 4399 cookie（`Uauth=…; Puser=…`）或网易 sauth JSON（`{"sauth_json":"…"}`） | 不用密码；cookie/sauth 等同于账号凭据，别外传。导出的 JSON（含被二次转义的 `{\"Uauth\":…}`）也能直接贴，会顺带用里面的 `udid`/`deviceid` |

   密码/账号只用于换 token，不写盘；4399 登录同样走 `tools/x19login`，一次拿齐 x19 + PE 两套 token（0.2.13 起 4399/cookie 登录也会做 PE 认证）。
2. 选 **房间类型**，再填对应信息：

| 类型 | 填什么 | 引擎参数 |
|---|---|---|
| 租赁服 | 房间号 / 房间名（可搜索），有密码填密码 | `RentalGame` + `/rental-server-*` |
| 联机大厅 | 房间号 / 房间名（可搜索），有密码填密码 | `LobbyGame` + `/online-lobby-*`；501 时报出组件 ID，手动领取 |
| 山头服 | 点「刷新山头服列表」选一个，或填 sid；邀请码可先加入 | `DomainGame` + `/domain-server-*` |
| 本地联机 | **4–8 位房间号**（可带房间密码）；501 时把报出的组件 ID 填到「组件 ID」 | 直接 `/online-lobby-room-enter` → `/online-lobby-game-enter` |
> 本地联机房间不会出现在「联机大厅」的搜索结果里，但可以按房间号**直接进房**（VQ 客户端也是这么做的）。
>
> **`501 物品还未获得` 到底是什么**：当前凭据对应的账号（**PE entity**）没有这间房绑定的联机专区商品。联机专区是 **PE 商城商品**（`channel_id=5`），归属记在 PE entity 上——同一个账号用 PC 凭据进同一间房照样 `501`，PC 商城也查不到该商品（回 `目标找不到`）。所以**领取和进房都要走 PE 通道**。
>
> **组件是手动领取的**（进房流程不会自动购买）。报错里会给出组件 ID：联机大厅是房间列表里的 `res_id`（例如 `4659475350398889607`），本地联机通常是房间号（`501` 响应里的 `entity` 是 `null`，不带组件 ID）。把它填到「组件 ID」后点 **「领取组件」**：
>
> 具体做了什么：① 先查 `/item-channel/query/search-item-channel-list-by-id`（`channel_id=5`）的 `buy_state`，**已经拥有就跳过下单**；② 走 PE 商城 `/pe-purchase-item/`，默认用 **Crow-Brother-Ads** 的请求形状 + `g79apigatewayobt.minecraft.cn`（`item_id`/`buy_path` 都在顶层，`item_id` 必须是 JSON 字符串），被判「参数错误」再退 VQ 形状 + `g79mclobt.minecraft.cn`；`code=16 目标找不到` 直接报错（PC 商城不卖联机专区商品，这里不再回退 PC）、`502 物品已经获得` 按成功处理；③ 领完自动重试**一次**进房，成功就把 `host:port` 直接显示出来（不会重复下单）。
>
> **「您的帐号在另一处登录」是什么**：不是手机抢了会话，而是**手里的 PE token 已经被下一次 `/pe-authentication` 顶掉**——网易每成功登录一次 PE，同账号之前的 PE token 立刻作废。Cubeloom 的处理：把 `peTokenAt` 存进 `session.json`；领组件/进房前 token 超过 30 分钟先刷新；真撞上就用 sauth 重登一次（同时换新 x19 + PE）再重试一次。
>
> **PC / PE 会互相挤**：做 PE 认证会把同账号的 x19 会话挤掉（PC 接口随后回「请先登录」，单靠「刷新登录态」救不回来），所以这里统一用 sauth 重登一次、一次换两套 token。PE 登录另有频控（连续登录十几次会回「操作过于频繁」），因此 PE 保鲜 30 分钟，冷却落盘到 `netease-bot/auth-cooldown.json`（20 分钟），引擎正在跑时不主动刷新。
>
> **启动引擎用哪套账号**：联机大厅 / 本地联机用 PE 的 `--UserID/--MD5Token`（配合 `--g79`，与 VQ 的 PE 模式一致）；租赁服 / 山头服仍用 PC 登录态。
>
> 手动兜底：面板「登录态」点 **「PE 通道登录」**（用存下的 `netease-bot/sauth.json`，0600，等同凭据），然后再点一次「领取组件」。
>
> 完整证据链、错误码表和限流坑见 [docs/组件领取排查.md](docs/组件领取排查.md)。
>
> **关于 PE（基岩版）通道**：`/pe-purchase-item/`、`/pe-user-item-purchase`、`/item-channel` 这些 g79 接口只认 PE 通道的 `entity_id + token`，拿 PC 的 x19 token 去调只会回 `参数错误`。登录时勾「同时登录 PE 通道」会用同一份 sauth 走一次 `/pe-authentication`（`PeSign` 签名 + G79 V12 AES，和 VQ 一致）；不勾也没关系——联机大厅/本地联机需要 PE 时，Cubeloom 会用 sauth 自动补一次。

3. 点 **「启动机器人 + 网易服务」**。

背后的链路是固定的：

```
账号/密码 ──stdin──> tools/x19login（Go：设备指纹 + mpay 登录，零第三方依赖）
                             │ entity_id + token
                             ▼
admin-server ──X19 动态签名──> g79mclobt.minecraft.cn
                             │ /rental-server/query/search-by-name
                             │ /rental-server-world-enter/get
                             ▼
              Program.exe --ServerIP … --UserID … --MD5Token …（argv，不经 shell）
```

端口分工（都在本机，可改）：

| 端口 | 用途 |
|---|---|
| 11451 | WS 服务（国际版 `/connect`） |
| 11452 | 网页面板（默认仅 `127.0.0.1`） |
| 11453 | 本机控制接口（面板 / CLI 调 `main.ts`） |
| 11454 | 网易版导入服务 `netease-service.ts`（`FB_NETEASE_PORT`） |
| 17999 | 机器人事件桥 TCP（`cubeloom_bridge` 插件监听，`FB_NETEASE_SOCKET`） |

- 密码只用于换 token，**不落盘、不进日志**；账号/房间/房间密码存在 `netease-bot/account.json`（0600）。
- 账号登录只支持**网易官服**（网易邮箱 / 手机号）；手机号填 **11 位大陆号码，不带 +86/区号**（带 `+86`、空格、横线会自动清理）。4399 等渠道服请用「高级 → mc.cfg」方式。
- token 只在 `admin-server` 内存里，默认 6 小时过期，过期后重新登录即可。
- 登录助手是 Go 写的（`tools/x19login`）：`npm run build:x19login` 构建本机版；
  `npm run build` 会自动产出 host + Windows 两个版本，打包时一起带进 `server/`。
- 房间地址、MD5Token 的生成逻辑在 `src/netease-room.ts`，有固定向量单测（与 VQ 1.6.2 / NeteaseLogin 逐字节对齐）。

### 免重复登录（保存 / 导出登录态）

登录成功后会把 `entity_id + token` 存到 `netease-bot/session.json`（权限 0600），
`admin-server` 启动时会自动读出来并调用登录助手刷新 token，所以重启面板/重开程序一般不用再登录。

面板「网易账号 / 房间」下面有五个按钮：

| 按钮 | 作用 |
|---|---|
| 导出登录态 | 下载 `cubeloom-netease-session-<uid>.json`（含 `entity_id` / `token`，有 PE 通道时也带 `pe_token`），可带到别的机器导入 |
| 导入登录态 | 选一个导出的 JSON，验证并刷新后直接登录 |
| 刷新登录态 | 手动用当前 token 换新 token |
| PE 通道登录 | 用登录时存下的 `netease-bot/sauth.json` 单独换一次 PE（基岩版）token，不用重输密码 |
| 清除保存 | 删除本地 `session.json` / `sauth.json`（当前会话仍可用，退出/重启后才需要重登） |

本机保存的文件（全部 0600，已 gitignore）：

| 文件 | 内容 |
|---|---|
| `netease-bot/account.json` | 账号、房间类型、房间号、房间密码、组件 ID（不含密码/token） |
| `netease-bot/session.json` | `entity_id + token`；有 PE 通道时还有 `pe_entity_id + pe_token + peTokenAt`（PE token 的取得时间） |
| `netease-bot/sauth.json` | 登录用的 sauth（换 PE token 用），**等同于凭据** |
| `netease-bot/lobby-cooldown.json` | 「快速匹配过于频繁」的 10 秒冷却，重启也不丢 |
| `netease-bot/purchase-cooldown.json` | 组件购买接口被限流后的 30 分钟冷却 |
| `netease-bot/auth-cooldown.json` | 网易登录频控（「操作过于频繁」）后的 20 分钟冷却，重启也不重置 |

> 登录态文件里的 token **等同于账号凭据**，不要发给别人；导入/导出走的是本机面板接口，面板本身仍需口令保护。

### 手动方式（mc.cfg / 环境变量）

引擎也认启动器导出的 `mc.cfg`，或者手写环境变量：

```bash
cp netease/netease.env.example netease/netease.env
chmod 600 netease/netease.env
#   FB_NETEASE_SOCKET=tcp://127.0.0.1:17999
#   FB_NETEASE_TOKEN=xxxx
```

```bash
export FB_NETEASE_BOT_CMD="$PWD/netease-bot/start-bot.bat"
export FB_NETEASE_SOCKET="tcp://127.0.0.1:17999"
export FB_NETEASE_TOKEN="$(node -p "require('./netease-bot/ntvector/scripts/cubeloom_bridge/cubeloom_bridge.json').token")"
npm run netease
```

`netease-service` 会在退出时把机器人一起收掉；`/status` 的 `managedBot` 字段能看到
pid / 重启次数 / 最后错误。细节见 [packaging/netease-bot/README.md](packaging/netease-bot/README.md)。

### 面板

`npm run admin` 打开面板（11452）。侧栏顶部先选 **国际基岩版 / 网易版**：选哪个就只显示哪个版本的页面（国际版是 WS 服务、结构导入、控制台；网易版是账号、房间、机器人）。左栏「网易版」页负责登录 / 房间 / 启停，「网易版（机器人 · 事件桥）」卡片会显示：

```
事件桥已连接 · 机器人 xxx · 服务器 x.x.x.x:xxxx · 协议 898（1.21.130）
```

页面上和进服相关的按钮/输入：

| 位置 | 内容 |
|---|---|
| 账号卡片 | 账号、密码、「登录」「短信验证码登录」「退出登录」、`同时登录 PE 通道` 勾选框（默认关） |
| 登录态 | 「导出登录态」「导入登录态」「刷新登录态」「PE 通道登录」「清除保存」 |
| 房间 | 类型下拉（租赁服/联机大厅/山头服/本地联机）、房间号/名称、房间密码、进服昵称、「搜索房间」「测试房间」 |
| 组件 | 「组件 ID」输入框 + 「领取组件」：先查归属（已拥有不再下单）→ PE 商城领取 → 自动重试一次进房 |
| 服务 | 「启动机器人 + 网易服务」「停止」「重启」，下面是实时状态与日志 |
| 手机 / 局域网访问 | 面板口令、开启/关闭局域网访问（远程模式用） |

搜索框除了房间号/房间名，还支持 `组件:<res_id>`（例如 `组件:4659475350398889607`）：按联机专区组件列出所有绑了它的房间，不知道房间号时比翻列表快。

「测试房间」只解析房间地址、不启动引擎，排错时最省事：能返回 `ip:port` 就说明账号、房间号、密码、组件都没问题。
联机大厅/本地联机在 PE token 过期时，这一步会先用 sauth 补一次 PE 登录（可能因为登录频控失败，日志里会写原因）。

### 使用

选结构文件（`.mcstructure` / `.bdx` / `.vt` / `.schem` / `.litematic` / `.schematic` / `.nbt`，或含这些文件的 `.mcworld` / `.zip`）→ 上传解析 → 「在网易服里导入」，自动跑三步：

1. **放置**：按 `FB_NETEASE_RATE`（默认 5 条/秒）限速下发 `setblock` / `fill`
2. **校验**：对表面抽样点发**幂等 setblock**（已经是目标方块算通过，缺的直接补上）
3. **完成**：报告通过 / 失败数量，进度同时推到面板和游戏内 actionbar

### 关键限制（实测）

- **不能用 `testforblock` 回读**：网易服会判 `bad_packet`（reason=90）踢线，所以校验用幂等 `setblock` 的回执代替
- **指令必须限速**：突发大量指令会被判「违规游戏行为」（reason=55）踢线；默认 5 条/秒，可用 `FB_NETEASE_RATE` 调，越低越稳
- 被踢后约 60 秒自动重连，重连后事件桥自动恢复
- 64×64×64（约 26 万方块）按 5 条/秒要跑约 15 分钟；**先用小结构确认原点和朝向**
- `.mcstructure` / `.bdx` / `.vt` 会带方块状态（朝向/颜色/半砖）；**`.vt` 的命令方块内容**会通过 `command_update` 补写（BDX/Java 投影只还原方块），告示牌文字暂未还原
- 网易版服务和 WS 版互不影响，可以同时跑（11454 / 11451 两个端口）

### 账号登录常见问题

| 现象 | 原因 / 处理 |
|---|---|
| 提示「缺少登录助手」 | 跑过一次 `npm run build:x19login`；打包版应自带 `server/x19login[.exe]` |
| 密码登录提示失败/风控 | 改用「短信验证码登录」；按提示填验证码，或按提示发上行短信后点「我发好了」 |
| 提示「请先登录网易账号」 | token 只在内存里，重启面板/超过 6 小时后需要重新登录 |
| 房间搜不到 | 房间号要填**完整数字 ID**（或房间名）；账号必须已购买/加入该租赁服 |
| 引擎起不来 | 确认 `netease-bot/ntvector/Program.exe` 已解压（`npm run setup:netease-bot`），且系统是 Windows x64 |
| 进服被踢、版本不符 | 用「高级 → 协议版本」覆盖，或换更新版本的 NTvector |
| 进房回 `501 物品还未获得` | 这间房的联机专区商品没在你账号的 **PE entity** 下：报错里会给出组件 ID，填到「组件 ID」点「领取组件」（PE 商城领取，领完自动重试进房） |
| `您的帐号在另一处登录` | 手里的 **PE token 过期**（每次 PE 登录都会顶掉旧 token）：点「PE 通道登录」再试；自动刷新失败时日志会写原因 |
| `物品已经获得`（`code=502`） | 组件本来就在你名下，按成功处理，不用再点 |
| `登录态已失效：请重新登录` | x19 token 被 PE 认证挤掉/过期：点一次「PE 通道登录」或重新登录，Cubeloom 也会自动用 sauth 重登一次 |
| `操作过于频繁` | 网易登录频控：`auth-cooldown.json` 记 20 分钟冷却，期间别重复点；购买/进房另有 30 分钟 / 10 秒冷却 |
| 本地联机「无法找到该房间」 | 房间号正确但房间已关闭/房主退出；换一个正在开着的房间号再试 |
| 桌面版「后台服务 20 秒内没有就绪」 | 0.2.4 起：端口被占用会自动复用（Cubeloom）或换端口；仍失败就看 `%APPDATA%\Cubeloom\logs\desktop.log`，或把失败对话框里的日志尾巴发出来 |

## 下载与使用（APK / EXE / AppImage）

推送到 `main` 或打 `v*` tag 时，GitHub Actions 会自动编译三端产物：
Actions 页面里对应 workflow 的 **Artifacts**（tag 构建还会附带 Release）。

| 平台 | 文件 | 怎么用 |
|---|---|---|
| Windows | `Cubeloom Setup <版本>.exe` / `Cubeloom-<版本>-win.zip` | 运行安装包；或解压后双击 `Cubeloom.exe` |
| Linux | `Cubeloom-<版本>.AppImage` | `chmod +x` 后直接运行 |
| Android | `Cubeloom-Android-<版本>-release.apk` | 传到手机安装（允许未知来源），打开 App；`npm run build:android -- --debug` 可出调试包 |

> **Windows 安装包现在是「自签名」的**：签名者显示为 `Cubeloom`，但证书不是 CA 签发的，SmartScreen 仍会拦一次
> （更多信息 → 仍要运行）。想彻底不弹，把随仓库分发的公钥证书
> [`packaging/desktop/codesign/cubeloom-selfsigned.crt`](packaging/desktop/codesign/cubeloom-selfsigned.crt)
> 装进「受信任的根证书颁发机构」和「受信任的发布者」（见「代码签名」一节的命令），或者以后换 OV/EV 证书。
>
> macOS 仍是未签名/未公证：需要 `xattr -dr com.apple.quarantine /Applications/Cubeloom.app`。
> 签名流水线已经接好，配好 secrets 后 CI 会自动签名（macOS 还会公证）。

### Windows（EXE，自带网易机器人）

1. 下载 `Setup` 安装包或 zip，安装/解压后启动 Cubeloom，面板在应用窗口里打开；
2. 同一台电脑上进游戏：`/connect ws://127.0.0.1:11451`；
3. 安装包内置 NTvector（43 MB）、登录助手 `x19login.exe` 与网易版服务：面板「网易版」页
   填网易账号 + 密码（或短信）登录，再填房间号，点「启动机器人 + 网易服务」即可；
   老的 `mc.cfg` 导入收在「高级」里；
4. 日志、面板口令、机器人配置在 `%APPDATA%\Cubeloom`（`netease-bot/account.json`、
   `netease-bot/ntvector/mc.cfg`）。

### Linux（AppImage）

```bash
chmod +x Cubeloom-*.AppImage
./Cubeloom-*.AppImage
# 没有 FUSE 的发行版：
./Cubeloom-*.AppImage --appimage-extract-and-run
```

数据在 `~/.config/Cubeloom`。游戏内 `/connect ws://127.0.0.1:11451`。

### Android（APK）

APK 有**两种运行方式**（右下角 ⚙ 随时切换）：

1. **本机模式**：App 内启动 Node 18 服务 + **Android 原生网易引擎**（Chaquopy Python 3.12），
   账号登录（Go 助手 `libx19login.so`）、房间解析、机器人进服都在手机内完成；
   同一台手机进游戏 `/connect ws://127.0.0.1:11451`。
2. **远程模式**：直接填电脑/服务器的面板地址（如 `http://192.168.1.10:11452/`），
   网易账号登录、房间解析、机器人进服都在那台机器上完成，手机只当遥控器。

> Android 原生引擎为实验特性：已在 Waydroid x86_64（Android 13）验证引擎启动、Python 3.12、登录链路和 RakNet 连接；arm64 真机与「进服后事件桥导入」还需要用真实租赁服账号验证。当前 release APK 约 **60 MB**（versionCode 36 / 0.2.2，含 Node 18 运行时、Python 3.12、两种 ABI 的引擎与 Go 登录助手）。

远程模式对方要允许局域网访问（面板里点一下就行）：

1. 电脑/服务器打开 Cubeloom 面板 →「网易版」→ **手机 / 局域网访问**；
2. 设一个面板口令（至少 6 位）→ **开启局域网访问**；
3. 重启 Cubeloom，面板会显示 `http://192.168.x.x:11452/`；
4. 手机 APK 右下角 ⚙ → **连接电脑 / 服务器** → 填这个地址。

也可以在启动时用环境变量（等价）：

```bash
FB_ADMIN_HOST=0.0.0.0 npm run admin   # 必须先有 admin/auth.json 口令，否则 fail-closed 拒绝启动
```

日志在应用私有目录 `files/cubeloom/nodejs-project/logs`（仅本机模式）。

### 代码签名

仓库的桌面/Android 打包都走「有证书就签名，没有就出未签名包」，不需要改代码。在
**GitHub → Settings → Secrets and variables → Actions** 里配置：

| Secret | 平台 | 内容 |
|---|---|---|
| `WIN_CSC_LINK` | Windows | Authenticode 证书 `.pfx` 的 base64（`base64 -w0 cert.pfx`） |
| `WIN_CSC_KEY_PASSWORD` | Windows | 导出 `.pfx` 时设的密码 |
| `CSC_LINK` | macOS | **Developer ID Application** 证书 `.p12` 的 base64 |
| `CSC_KEY_PASSWORD` | macOS | `.p12` 密码 |
| `APPLE_ID` | macOS 公证 | Apple 账号邮箱 |
| `APPLE_APP_SPECIFIC_PASSWORD` | macOS 公证 | App 专用密码（appleid.apple.com 生成） |
| `APPLE_TEAM_ID` | macOS 公证 | 团队 ID（开发者后台 Membership 页） |
| `CUBELOOM_KEYSTORE_B64` | Android | release keystore 的 base64（可选） |
| `CUBELOOM_KEYSTORE_PASSWORD` / `CUBELOOM_KEY_ALIAS` / `CUBELOOM_KEY_PASSWORD` | Android | 对应 keystore 的口令/别名 |

- Windows 只配 `WIN_CSC_LINK` 即可签名；macOS 只配 `CSC_LINK` 会签名但不公证（CI 会打 warning）。
- macOS 公证需要 **Hardened Runtime**，`tools/build.mjs` 已经打开，并在
  `packaging/desktop/entitlements.mac.plist` 里放开了 Electron 需要的 JIT 与原生库加载。
- Linux 的 AppImage 不做签名。
- **当前仓库的 Windows 证书是自签名的**（`CN=Cubeloom`，2026-11 签发、2029-11 到期，公钥在
  `packaging/desktop/codesign/cubeloom-selfsigned.crt`）。信任它：

  ```powershell
  certutil -addstore Root packaging\desktop\codesign\cubeloom-selfsigned.crt
  certutil -addstore TrustedPublisher packaging\desktop\codesign\cubeloom-selfsigned.crt
  signtool verify /pa /v Cubeloom.Setup.0.2.1.exe
  ```

  只想看签名者是谁、不装证书：`signtool verify /pa /v` 会提示「证书链未受信任」，但 Subject 仍是 `CN=Cubeloom`。
- 配了证书的那一端会带 `--config.forceCodeSigning=true`：签名失败会直接让构建失败，不会悄悄产出未签名包。
- 本地验证（需要 electron-builder 26）：

  ```bash
  npm run build
  CSC_LINK=file:///path/to/cert.p12 CSC_KEY_PASSWORD=*** \
    npx --yes electron-builder@26 --project build/desktop --mac
  ```

### 从源码构建

```bash
npm install            # tsx / esbuild / 测试依赖
npm run build:x19login # 网易登录助手（Go，本机版；Android 侧另编 libx19login.so）
npm run build          # server / desktop / portable / mobile bundle
npm run build:engine   # Linux/macOS 原生网易引擎（不用 Wine；CI 会自动跑）
npm run build:engine:android  # Android arm64/x86_64 原生引擎（Chaquopy Python 3.12）
npm run dist:linux     # AppImage；Windows/macOS 用 dist:win / dist:mac
npm run build:android  # release APK（自动生成本地 keystore；可用 CUBELOOM_KEYSTORE 指定）
npm run build:android -- --debug  # debug APK（开发用）
```

> 打 APK 需要 **Gradle 8.13**（AGP 8.12 不兼容 Gradle 9.x）：`GRADLE_BIN=/path/to/gradle-8.13/bin/gradle npm run build:android`；
> Android 原生引擎另需 NDK 27（`ANDROID_NDK_HOME`）与 Go 的 android/amd64、android/arm64 目标。
> `build:android` 每次都会重新打 `build/mobile` bundle（以前按「已存在就跳过」导致 APK 里是旧面板/旧服务端）。

## 安全说明

聊天栏 `-` 命令会在服务端执行 JavaScript，这是本项目的核心玩法，也因此必须说清边界：

- 沙箱基于 `node:vm` 独立上下文：脚本里 `process` / `require` / `Buffer` 不可达，字符串构造（`Function` / `eval`）被禁用，单条命令默认 5 秒超时（`FB_SANDBOX_TIMEOUT`）
- **已知逃逸链已封堵**：几何库（VoxelGeometry）打包后在上下文**内部**求值，`plot` / `setBlocks` / `session` 等宿主 API 通过隐藏桥接暴露——脚本拿到的是上下文函数，宿主对象/函数不会外泄。
  以前的 `plot.constructor('return process')().getBuiltinModule('child_process')...` 和 `sphere(1).constructor.constructor('return process')()` 现在都拿不到宿主（`test/sandbox.test.ts` 17 条用例锁死）
- **它仍然不是"无能力"沙箱**：`node:vm` 本身不是安全边界；并且 `setBlocks` / `session.sendCommand` 按设计就能改世界、发任意原版命令。要跑完全不可信的脚本，请把整个服务放进容器/虚拟机
- 认证默认值：本机（`127.0.0.1` / `::1`）连接免验证；**局域网或公网设备连进来必须先发 `--login <令牌>`**，令牌在启动日志里打印，可用 `FB_LOCAL_TOKEN` 固定
- 反向代理/隧道（cloudflared、nginx、frp）转发进来的连接即使远端显示为 `127.0.0.1`，只要带 `X-Forwarded-For` / `X-Real-IP` / `CF-Connecting-IP` 就按外部连接处理，必须 `--login`
- 要让所有来源都免验证（不推荐）：`FB_ALLOW_ANON=1`

自测：`npm run check:sandbox`（39 项断言）+ `npm test`（113 条：沙箱逃逸/修补器/坐标契约/格式解析/鉴权/发送队列/网易桥/托管机器人/网易登录签名与房间解析/PE 通道凭据）。


## 目录

```
main.ts              WS 服务
admin-server.ts      本地管理面板
cli.mjs              终端交互版
netease-service.ts   网易版事件桥
src/                 结构解析（BDX/VT/ZIP/Java NBT）/ 沙箱 / 会话 / 发送队列 / 网易桥 / 网易登录（x19 + PE）与房间解析
admin/               面板前端（原生 HTML/CSS/JS，无构建）
packaging/           desktop（Electron）/ android（APK）/ mobile / portable / netease-bot
vendor/ntvector/     随仓库分发的网易机器人（MIT，含校验值）
tools/x19login/      网易账号登录助手（Go，含 NeteaseLogin 的 MIT 副本）
test/                回归测试（node --test，113 条）
tools/               构建、打包、自测脚本
deploy/              systemd 单元模板
tsconfig.json        类型检查配置（npm run typecheck）
```

## 已知限制

- 放置层做 **3D 贪心合块**：实心区域用一条 `fill` 覆盖（16³ = 1 条，64³ = 8 条，旧版要 26 万条 `setblock`）。规划时会对 6 种轴向顺序各试一遍取最大盒子；单条 `fill` 上限 **32766**（`/fill` 含端点计数，32768 会被拒），超出自动切片
- **重力/附着方块不进 `fill`**（沙、砂砾、混凝土粉末、火把、铁轨、门、告示牌、作物、藤蔓…）：先放完实心块，再自下而上逐块 `setblock`，避免批量放置时掉落/脱附
- 限速/体积可调：`FB_FILL_MAX`（WS 版）、`FB_NETEASE_FILL_MAX`（网易版），设成 `1` 退回逐块 `setblock`
- 网易登录助手内的 mpay 实现来自 [NeteaseLogin](https://github.com/DHY0627/NeteaseLogin)（MIT），已随仓库 vendor
- 管理面板为单实例本地工具，没有账户体系；若要多人使用请自行加反代与访问控制
- 网易同一账号的 PC 会话与 PE 会话互斥：面板的 PE 通道复选框固定勾选、不可取消（登录时就拿 PE token，失败即登录失败）；联机大厅/本地联机与组件领取**只走 PE**，没有 PE 登录态会直接报错提示重新用 PE 模式登录，不再偷偷回退 PC 通道
- `.vt` 的告示牌文字、BDX 的命令方块内容尚未还原；`.schem` 等 Java 投影只还原方块 ID
- 组件领取必须走 PE 通道（联机专区是 PE 商城商品，归属记在 PE entity 上）；PE 登录有频控，短时间反复「领取组件」会被网易按「操作过于频繁」拦住，等 20 分钟即可
- 联机大厅/本地联机启动引擎时用的是 PE 的 `--UserID/--MD5Token`；这条路径的进服实测还缺一个真实开着的房间（HTTP 层已验证能拿到地址）

## 贡献

提交前请跑：

```bash
npm run check:sandbox   # 39 项断言
npm test                # 113 条
npm run typecheck
```

Issue / PR 都欢迎。涉及许可证或上游署名变更的改动，请在 PR 描述里说明理由。

## 免责

本项目与 Mojang、Microsoft、网易均无关联。使用相关服务时请遵守对应服务条款。
