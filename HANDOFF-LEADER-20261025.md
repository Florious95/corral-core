# Leader 权威交接与终极收尾案卷（2026-10-25）

> **受众**：写给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。后继只读本案卷及指向的权威文件，即可 100% 无缝接上进度，无需回放整段历史。  
> **当前交付基线**：
> - **用户裁定**：“收尾 没有太大的问题 认可、喜欢”。
> - **最新交付 APK（含全新品牌图标与多主机完备功能）**：`corral-app-multihost-newicon-b715f10.apk`
>   * **115 网盘提取码**：**`cs0ludkcyw5mgdmv0`**
>   * **文件 MD5**：`32d06ab611176fec821c02ff58722cbe`
>   * **文件 SHA-256**：`89a6e69cd01e1fe5d99a5bb8b19e9dcd420e1703a5bae4ccbce9fdc3dac5a388`
>   * **对应代码提交**：`corral-app` PR #91（Commit `b715f10ed`）
> - **服务端生产运行**：生产 9900 守护进程（**PID `7912`**），监听 `0.0.0.0:9900`。
> - **团队状态**：全员 TeamMate 已切换为 **Grok 4.7**（基于 xAI 订阅额度），工作席位（`developer`, `tester`, `app-tester`, `sol`）已执行 `reset-agent --discard-session` 恢复纯净初态，`opus` 已安全停机，核心调度席 `leader`（Pane `%65`）通信信道 100% 畅通。

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
系统刚刚连续攻克并完成了三大重大战略任务并经真机与模拟器验收：
1. **多主机并发连接与双级目录别名定制（PR #91）**：App 支持同时并发连接本机 Mac 与远程 Mac mini（双主机双网络长连接在线）；L1 一级目录平铺聚合，每行右侧挂载专属主机别名 Chip；L2 二级目录顶栏与 TUI 终端右上角浮层同源展示主机别名；4 处入口点击均可即时改名且本地持久化；连接中心重构为清晰的三步向导，支持相册二维码图片极速配对（175ms）；已合入官方全新品牌图标。
2. **Issue #89 开启新会话失败彻底治本（PR #90 / #46）**：修复了 `conversation_created` 缺 ref 误报成功及 GUI 会话内 `new_session` 未即刻投影清空的双重缺陷，独立测试全绿并入基线（Commit `0f6c1c420`）。
3. **Cursor GUI 模式适配服务端（PR #45）与客户端组件库（PR #88）**：双向 JSON-RPC stdio 管道、NF-01 异步内存屏障、CL-01 会话恢复、34 类工具转码、CR-01 单连接互斥及 Android 7 型 Compose 卡片库全部全绿闭环。

当前处于**多主机与全新图标 APK 已交付 115、用户确认认可喜欢、全团队完成重置清理收尾**的完全稳态。

### 0.2 开口第一句
> “报告用户：多主机并发连接、双级别名定制、连接中心三步向导及全新 Corral 品牌图标版本 APK（`corral-app-multihost-newicon-b715f10.apk`，115 提取码 `cs0ludkcyw5mgdmv0`）已正式交付收尾！全团队工作席位已完成重置清理，测试模拟器已安全关闭，生产服务稳健运行，请指示下一阶段工作重心！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261025.md`；
2. **多主机架构与事实案卷**：
   - 全量技术事实案卷：`server/docs/blueprints/OPUS-MULTI-HOST-ALIAS-FACTUAL-DOSSIER.md`（566 行详细源码挂载点、数据模型与实测网络参数）；
   - 测试设计方案：`.team/nodes/multi-host-testing/TEST-DESIGN.md`；
   - 模拟器最终验收收据：`.team/nodes/multi-host-testing/evidence/run-20261024T1915-fix/RECEIPT.md` 与 `FIX-RECEIPT.md`；
3. **Cursor GUI 适配规范正本**：
   - M4 真实网络接线任务书：`server/docs/blueprints/CURSOR-GUI-M4-WIRING-SPEC.md`；
   - 驱动兼容路由裁定：`server/docs/contracts/ADR-M4-DRIVER-COMPAT-ROUTING.md`（DR-01）；
   - 顺序日志裁定：`server/docs/contracts/ADR-M4-INGRESS-JOURNAL.md`（IJ-01）；
   - 部署防御 Guard 裁定：`server/docs/contracts/ADR-M4-DEPLOY-GUARD.md`（DG-01/02）；
4. **团队协作准则**：`/Users/alauda/.pi/agent/AGENTS.md` 与 `/Volumes/nvme/Projects/远程Agent安卓/AGENTS.md`。

### 0.4 恢复动作与复活命令序列
```bash
# 1. 检查 Team Agent 节点与健康状态（确认 Grok 4.7 在线，Opus 停机）
team-agent status --json

# 2. 检查信道与 Leader 绑定状态（当前 Leader 绑定 %65）
team-agent doctor --workspace . --comms --json

# 3. 检查生产 daemon 状态（必须监听 0.0.0.0:9900，PID 7912）
lsof -nP -iTCP:9900 -sTCP:LISTEN

# 4. 检查 Android 设备状态（确认测试模拟器已干净退出）
/Users/alauda/Library/Android/sdk/platform-tools/adb devices
```

### 0.5 恢复工作流程（后继执行纪律，严格按步骤执行）
1. **第一步（先核对，后开口）**：
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `7912` 处于 LISTEN 状态；
   - 执行 `/Users/alauda/Library/Android/sdk/platform-tools/adb devices` 确认无挂起的孤儿模拟器；
   - 执行 `team-agent doctor --workspace . --comms --json` 确认信道 pass；
2. **第二步（恢复期间的铁律禁令）**：
   - **绝对禁止 亲力亲为编写代码、直接查看代码、轮询或通过 tmux 偷看 teammate 界面**；
   - **绝对禁止 任何形式的 sleep 轮询或反复主动检查收件箱（必须保持纯被动事件驱动）**；
   - **绝对禁止 擅自开启或给 `opus` 发送消息（未经用户明确指令，严禁联系 opus）**；
   - **绝对禁止 擅自重启生产 9900 守护进程或修改已有上线配置**；
3. **第三步（判“恢复完毕”的标准）**：
   - 各工作节点处于 fresh 空闲态，模型均为 `grok-4.7`，信道检测 pass，可以开始接受用户的新指令。

---

## §1 身份与不变量（怎么干活的铁律）

1. **Leader 编排铁律（每次回复必带）**：
   - **禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。从现在开始，你每次回复都得把这个准则重新打印一遍，在回复里面重新打印一遍。**
2. **绝对封杀 sleep 轮询反模式（血的教训）**：
   - 严禁使用任何 `sleep` 或循环调用 `team-agent inbox` 试图等待结果；
   - 任务一旦派发完毕，**当次回合立即停止、立刻交出控制权**；
   - 纯被动响应：所有 Teammate 消息均由 Harness 自动注入会话中，未收到消息前保持绝对静默，绝不派生任何探测指令；
3. **TeamMate 模型编制与调度纪律（2026-10-24 用户最新裁定）**：
   - **所有通用工作席位全量换装为 Grok 4.7 模型**（基于 xAI 订阅额度）：
     * `developer`：`provider: grok`, `model: grok-4.7`, `bypass: true`；
     * `tester`：`provider: grok`, `model: grok-4.7`, `bypass: true`；
     * `app-tester`：`provider: grok`, `model: grok-4.7`, `bypass: true`；
     * `sol`：`provider: grok`, `model: grok-4.7`, `bypass: true`；
   - **`opus`（Claude Opus 5.5）**：
     * 高级模型，必须经过用户明确授权方可启动；
     * 交互与案卷指令必须 100% 全英文；
     * 必须由开发席位（Grok 4.7）先通读代码提炼出全量技术事实案卷后，再清空重置 Opus 注入，严禁让 Opus 盲目探索；
     * 任务交付后记录 ISO-8601 时间戳，执行 1 小时质保回流窗口。

---

## §2 排期与重大成果复盘

### 2.1 本轮连续攻坚战果对账清单：

| 任务模块 | 核心解决问题 / 痛点 | 架构与实现方案 | 验收结果与证据 |
|---|---|---|---|
| **多主机并发连接与双级别名定制（PR #91）** | 1) 原有 App 仅能连单主机，连新主机必断旧主机；<br>2) 多主机项目缺乏直观标记；<br>3) 连接中心步骤繁琐混乱 | 1) `ServiceWire` 建立多主机连接池，前台主连接与后台保活连接并发维持；<br>2) L1 目录平铺聚合，右侧挂载所属主机别名 Chip，Key 格式重构为 `"$hostId:$id"` 防碰撞；<br>3) L2 会话目录顶栏与 TUI 终端右上角浮层同源展示主机别名；<br>4) 4 处入口即时修改别名，本地 SharedPreferences JSON 持久化；<br>5) 连接中心重构为三步向导（Tailscale 可选、主机发现、Token/扫码/相册导入二维码配对），带 400ms 防抖门禁；<br>6) Cherry-pick `74cb3baa6` 合入官方全新 Corral 品牌图标 | **模拟器真机实测 100% PASS！**<br>本机与 Mac mini 双机并发在线；相册二维码导入 175ms 极速连通；冷启静置 240s 别名完好；TUI 排布耗时 547ms/782ms 无回退；1 小时质保窗口内完成闭环。APK MD5: `32d06ab611176fec821c02ff58722cbe`，115 提取码 `cs0ludkcyw5mgdmv0` |
| **Issue #89（开启新会话失败）彻底治本（PR #90 / #46）** | 1) 客户端创建会话若服务端 ok=true 缺 ref 时误报成功导致挂载空 SessionID 卡死；<br>2) 会话内开启新会话未即刻清空历史投影 | 1) 客户端强校验 ref 非空，严格拒绝空 ref 假成功；<br>2) 原生确认成功即立刻投影清空会话，不再依赖晚到的 reset 包；<br>3) cancelled=true 与模糊响应显式报错并安全保留历史 | **独立盲测全绿！**<br>新增测试 5/5 PASS，服务端 878 项测试 0 失败，全量回归 CAND_ONLY=[]，代码已合并推送 |
| **Cursor GUI 模式全量适配（PR #45 / PR #88）** | 无法在 GUI 模式下使用 Cursor，缺乏高级卡片呈现与双向交互 | 1) 服务端接入官方隐藏子命令 `agent acp`（双向 JSON-RPC stdio）；<br>2) 原生 tmux `pipe-pane` 管道驱动；<br>3) NF-01 异步内存屏障与 CL-01 会话恢复；<br>4) 34 类工具/Diff/Thinking 转码为标准卡片；<br>5) CR-01 单连接互斥与 Android 7 型 Compose 卡片库 | **双端全绿出包！**<br>服务端 78/78 PASS，61 项 -race 全绿；Web 122/122 PASS；Android 新增 19 项卡片测试全绿，出包成功 |

---

## §3 P0 / 插队项复盘与教训总结

### 3.1 本轮插队重大项与教训

1. **App 桌面图标仍为旧图标（P0）**：
   - **死因**：分支 `feat/multi-host-connection-and-alias` 是从早期提交切出的，从未合入 `main` 上的新图标提交 `74cb3baa6`（108,670 字节全新高清图标），导致打出的包依然包含 9,722 字节的旧图；
   - **解决**：在工作树执行 `git cherry-pick 74cb3baa6`，重新编译并解包确证 108,670 字节资源就位，重新打包上传 115（`corral-app-multihost-newicon-b715f10.apk`）。
2. **TUI 会话顶栏未渲染别名 Chip（1 小时质保内捕获）**：
   - **死因**：Opus 在初次交付时仅在二级会话列表（`SessionListScreen`）顶部挂载了别名，未考虑到进入具体 TUI 终端全屏后顶栏无标题；
   - **解决**：在 1 小时质保窗口内打回 Opus 热上下文，Opus 迅速在终端右上角浮层挂载了别名 Chip（`content-desc 主机 <别名>`），点击可弹出改名弹窗，测试复测通过。
3. **向导 Step 1 “跳过” 连击误穿透（1 小时质保内捕获）**：
   - **死因**：Step 1 的“跳过”按钮与 Step 2 出现的第一张主机卡片位置在屏幕上完全重叠，快速连击时误触了第二张卡片直接跳入 Step 3；
   - **解决**：Opus 增加了 400ms 按钮防抖门禁，快速连击被安全拦截，稳稳落在 Step 2。
4. **轮询反模式检讨（极其深刻的教训）**：
   - **现象**：Leader 曾一度使用 `sleep 10` 与连续 `team-agent inbox` 试图探测结果，不仅疯狂浪费上下文，更严重违反纪律；
   - **根除**：彻底封杀 `sleep` 与主动查询，全流程 100% 依赖 Harness 自动消息注入，当次回合派完任务立即交出控制权。

---

## §4 在途未收尾任务与下阶段计划

1. **PR 归整与合流**：
   - **PR #91**（多主机并发连接与连接向导）：分支 `feat/multi-host-connection-and-alias`（Commit `b715f10ed`），已通过模拟器全量验收与 1 小时质保，待并线合入；
   - **PR #45**（`corral-serve` Cursor 适配器）：待后续并线；
2. **Cursor GUI M4 真实网络接线（后续重点）**：
   - 架构正本《CURSOR-GUI-M4-WIRING-SPEC.md》已就绪；
   - 后续步骤：在服务端 9900 挂载 1.1 Profile 协商端点，使用 Deploy Guard 安全热替换生产 9900 守护进程，并在移动端正式激活 Cursor GUI 会话真实网络流。

---

## §5 运维与外部

- **最新交付文件凭证**：
  * 文件名：`corral-app-multihost-newicon-b715f10.apk`
  * 115 提取码（Pickcode）：**`cs0ludkcyw5mgdmv0`**
  * 文件大小：`42,108,538` 字节
  * 文件 MD5：`32d06ab611176fec821c02ff58722cbe`
  * 文件 SHA-256：`89a6e69cd01e1fe5d99a5bb8b19e9dcd420e1703a5bae4ccbce9fdc3dac5a388`
  * 115 文件 ID：`3547616265877063344`
- **生产服务状态**：
  * 常驻 PID：**`7912`**（监听 `0.0.0.0:9900`）；
  * 二进制 SHA-256：`daa7db5b9d01c49701183b7de5dfd77ac3f40f6670b6212414d094bc50a81e50`；
- **115 CLI 上传工具**：`~/.pi/agent/skills/115-cloud-cli/scripts/115-cli upload <本地文件> / --name <远程文件名> --json`；
- **真实物理测试基座**：
  * 本机 Mac：`192.168.31.116` / TS `100.75.207.88` (`macbook-pro-1`)，端口 `9900`；
  * Mac mini：`192.168.31.200` / TS `100.84.14.103` (`alaudamac-mini`)，端口 `9900`。

---

## §6 收尾与环境清理规范（Teardown & Cleanup 100% 达成）

1. **测试模拟器与测试进程完全清理**：
   - 执行 `adb devices` 验证无任何挂载模拟器，测试 AVD 实例已干净退出；
   - 生产 9900 服务稳定常驻，零孤儿进程残留；
2. **工作席位上下文彻底重置（Agent Session Reset）**：
   - 已对 4 个通用工作席位执行 `reset-agent --discard-session`：
     * `developer`：已重置，会话 ID `30483e4d...`；
     * `tester`：已重置，会话 ID `8feea114...`；
     * `app-tester`：已重置，会话 ID `95181b52...`；
     * `sol`：已重置，会话 ID `218120c0...`；
   - 🔴 **`opus` 席位状态**：已执行 `stop-agent` 完全停机（`stopped: true`），避免闲置资源消耗；
   - 🔴 **常驻核心调度席保护**：`leader`（Pane `%65`）保持完好，状态机健全。

---

## §7 安全约束（原文严格保留，不可弱化）

1. **凭据绝对禁现**：
   - 配对 Token、Tailscale AuthKey、私钥及会话凭据严禁在任何日志、截屏、commit 信息或对话中明文输出；
   - 严禁通过带参数的 `ps aux` 暴露进程 token；
2. **禁止写 memory**：
   - memory 系统已废止，关键技术沉淀严格写入对应项目的 skill 文件或 `docs/contracts/` 契约文档；
3. **文件传输严禁 SCP**：
   - 必须通过 Git 仓库或专用打包交付物完成，严禁 SCP；
4. **禁止大目录盲目搜索**：
   - 严禁对大目录执行无边界的 grep find，避免 I/O 阻塞。

---

**案卷编制人**：远程Agent安卓 团队 Leader  
**案卷生效日期**：2026-10-25  
**Git 基线**：Commit `b715f10ed` (PR #91) / Commit `0f6c1c420` (主分支)
