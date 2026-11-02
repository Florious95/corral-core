# Leader 权威交接与终极收尾案卷（2026-11-02·最新大一统版）

> **受众**：写给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。后继只读本案卷及指向的权威文件，即可 100% 无缝接上进度，无需回放整段历史。  
> **交接侧重点（收尾指令）**：全套环境现场彻底清理、僵尸资源清零、执行席位状态复位、最新生产双端交付凭证对账、未竟真机反馈与后续演进路线。  
> **当前最高准则**：
> **“禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。”**（从现在开始，每次回复都必须携带并无条件执行）。  
> **生产运行基线**：
> - **生产 9900 守护进程**：**PID `75777`**（`agentmirrord`，稳定监听 `0.0.0.0:9900`）。
> - **最新交付 APK（含 Cursor Agent GUI ↔ TUI 双向原地转换、TS 自启持久化、向导取消、Back 手势、全新纯图标切换键、原封不动参数透传）**：
>   * 文件名：`corral-app-cursor-ec279fb.apk`
>   * **115 网盘提取码**：**`birig07qd9pmy83ar`**
>   * 文件大小：`45,240,065` 字节（约 43.14 MB）
>   * MD5：`ec279fbfa79042a94e317c2cd594ee2d`
>   * 115 文件 ID：`3549215202341815615`

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
全团队已完成 600GB 磁盘激进清理（净释放 786.46GB）、团队成员全量升级为 Pi 驱动的 GPT 6.1 Sol、Cursor 原地双向无缝转换闭环交付（115 提取码 `birig07qd9pmy83ar`）、方案 B HTTP 极简消息注入通过 Live 验收并在 Team Agent 官方仓库闭环 Issue #401，测试环境已完成彻底收尾清理，各执行席位均已重置为干净初态。

### 0.2 开口第一句
> “报告用户：Cursor 原地双向转换（GUI ↔ TUI）、方案 B HTTP 极简消息注入接口（`POST /api/panes/{pane_id}/inject`）、以及 600GB 磁盘深度清理（净释放 786.46GB）已全部圆满交付！全团队 4 大执行席位已全量升级为 Pi 驱动的 GPT 6.1 Sol，全套测试环境已彻底清理收尾并完成席位上下文重置，请您指示下一阶段工作重心！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261102.md`；
2. **全局编排与调度铁律**：`/Users/alauda/.pi/agent/AGENTS.md`（最高优先级：**端到端任务统一由 Opus 5.5 闭环交付，验收通过后必须立即重置其上下文；基本工作席位与高级模型席位统一由 Pi 驱动的 GPT 6.1 Sol 承担**）；
3. **Cursor 双向转换权威技术案卷**：
   - 事实总纲：`.team/nodes/cursor-gui-tui/OPUS-COMPLETE-MISSION-DOSSIER.md`；
   - 根因分析：`.team/nodes/cursor-gui-tui/ROOT-CAUSE.md` 与 `.team/nodes/cursor-gui-tui/PERF-ANALYSIS.md`；
   - 实测报告：`.team/nodes/cursor-gui-tui/ACCEPTANCE-REPORT.md`；
4. **方案 B 外部消息注入规范**：
   - 接口契约正本：`.team/nodes/http-gui-injection/ARCH-BLUEPRINT.md`；
   - 物理实测报告：`.team/nodes/http-gui-injection/ACCEPTANCE-REPORT.md`；
5. **磁盘清理验收报告**：
   - 机器收据：`.team/nodes/disk-cleanup/CLEANUP-REPORT.md`。

### 0.4 恢复动作与复活命令序列
```bash
# 1. 检查生产 9900 服务状态（确认 PID 75777 在听）
lsof -nP -iTCP:9900 -sTCP:LISTEN

# 2. 检查移动端设备（确认模拟器已安全关闭）
/Users/alauda/Library/Android/sdk/platform-tools/adb devices

# 3. 检查团队席位健康（确认 4 个 Pi Sol 席位 + 1 个 Opus 席位全部 running/idle）
team-agent status --json

# 4. 检查信道与 Leader 绑定状态
team-agent doctor --workspace . --team regressions-20260907 --json
```

### 0.5 恢复工作流程（后继执行纪律，严格按步骤执行）
1. **第一步（先核对，后开口）**：
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `75777` 正在监听；
   - 执行 `/Users/alauda/Library/Android/sdk/platform-tools/adb devices` 确认为空；
   - 执行 `team-agent status --json` 确认 5 大席位全量在线处于 `idle` 初态；
2. **第二步（恢复期间的铁律禁令）**：
   - **绝对禁止 亲力亲为编写代码、直接查看业务代码、轮询或通过 tmux 偷看 teammate 界面**；
   - **绝对禁止 任何形式的 sleep 轮询或反复主动检查收件箱（纯被动事件驱动）**；
   - **绝对禁止 未经用户明确许可擅自重启生产 9900 守护进程或修改已有上线配置**；
3. **第三步（判“恢复完毕”的标准）**：
   - 各工作节点处于 fresh 空闲态，信道检测 pass，可以开始接受用户的新指令。

---

## §1 身份与不变量（怎么干活的铁律）

1. **Leader 编排铁律（每次回复必带，一字不差）**：
   - **禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。**
2. **端到端闭环与 Opus 5.5 调度铁律（AGENTS.md 最高指令）**：
   - 所有端到端任务点统一由基于 Claude Code 开启的 Opus 5.5（`claude-opus-5-5`）负责闭环交付，其余节点协同配合进行代码工程探索与测试；
   - 此处的“端到端”严格指“开发与测试循环完全验收通过”（测试发现问题直接交由 Opus 5.5 修复至确认无误）；
   - **任务彻底通过验收闭环后，必须立即重置 Opus 5.5 的会话上下文（`team-agent reset-agent opus --discard-session`）**！
3. **绝对封杀 sleep 轮询反模式**：
   - 严禁使用任何 `sleep` 或循环调用 `team-agent inbox` 试图等待结果；
   - 任务一旦派发完毕，**当次回合立即停止、立刻交出控制权**；
   - 纯被动响应：所有 Teammate 消息均由 Harness 自动注入会话中，未收到消息前保持绝对静默；
4. **TeamMate 模型编制（2026-11-02 最新基线）**：
   - `developer`、`tester`、`app-tester`、`sol`：**全量由 Pi 驱动的高级模型 `openai-codex/gpt-6.1-sol` 承担**（`provider: pi`, `model: openai-codex/gpt-6.1-sol`, `effort: xhigh`, `dangerously_skip_permissions: true`）；
   - `opus`：运行于 **Claude Opus 5.5**（`provider: claude`, `model: claude-opus-5-5`），沟通必须全英文。

---

## §2 排期与重大成果复盘

### 2.1 本轮连续攻坚战果对账清单：

| 任务模块 | 核心解决问题 / 痛点 | 架构与实现方案 | 验收结果与证据 |
|---|---|---|---|
| **Cursor Agent GUI ↔ TUI 双向原地转换** | 1) 原有 Cursor 仅支持新开，无法接管已有 TUI 窗格；<br>2) 幽灵子进程 `worker-server` 造成进程歧义与 `source_unavailable`；<br>3) 切换失败时终端流断开导致 45s Loading 遮罩死锁；<br>4) 上游 TUI 与 ACP 双存储隔离限制 | 1) **进程精准识别**：`bridge/native_cursor.go` 穿透识别内核启动命令行，100% 原始参数保真透传（保留 `--force`、`--yolo` 与代理 PATH）；<br>2) **双存储隔离妥善处置**：绝不捏造假连续性，TUI->GUI 升迁诚实开启/恢复 ACP 会话，原聊天记录完好保留在 Cursor 官方历史库；<br>3) **会话精准记忆**：窗格持久化记忆 ACP 会话 ID，GUI->TUI 降级（559ms 极速复原 `--mode ask --trust`）后再升迁精准恢复同一会话；<br>4) **豁免幽灵子进程**：将 `worker-server` 加入 toolCommands 豁免识别，根治 `source_unavailable`；<br>5) **断流秒级结算**：修复 `onStreamClosed` 立即终结挂起状态，消除 45s 假死 | **双端实测 100% PASS！**<br>1) 单元测试 46 项全绿（`ConversationModeSwitchHubTest` 9 项全绿），Go 测试 745 项通过；<br>2) 模拟器实测证实：TUI->GUI 升迁无报错、降级 559ms 完美复原原参数、再升迁精准恢复原会话 ID；<br>3) 最新 APK 已在 115 交付（`corral-app-cursor-ec279fb.apk`，提取码 `birig07qd9pmy83ar`）。 |
| **方案 B 外部极简 HTTP REST 消息注入接口** | 外部工具（如 Team Agent 协调器）在仅知 Tmux `%pane_id` 情况下，如何向处于 GUI 模式的节点安全注入消息，且零消息 ID 维护负担 | 1) **极简端点**：`POST /api/panes/{pane_id}/inject`，兼容字面量与 URL 编码格式；<br>2) **零外部 ID 负担**：请求体只需 `{"message": "..."}`，未传 `id` 服务端自动补齐 `inj-<hex>` 并原样回传；<br>3) **防误用安全门禁**：TUI 窗格请求直接返回 400 阻断（提示：`pane is in TUI mode; use tmux send-keys`），杜绝污染底层终端；<br>4) **同步注入保障（`InjectTransport`）**：复用移动端序列化通道，确保 200 返回瞬间指令已物理送达底层 Agent 管道 | **隔离环境 Live 物理验收 100% PASS！**<br>1) 针对性单测 14 项全绿；<br>2) 隔离环境 curl 实测证实：向 GUI 窗格注入返回 200，底层 Pi/Grok/Cursor 真实收到消息并立刻开始思考回复；向 TUI 窗格请求精准返回 400 阻断；未传 ID 自动生成。 |
| **600GB 磁盘空间激进清理战役** | 主仓与工作区长期累积了 391 个历史 worktree 与庞大编译缓存，NVMe 存储占用高达 96%（仅剩 101GB 可用） | 1) 由 Pi 驱动的 GPT 6.1 Sol（`cleaner-sol`）执行全盘穿透审计与激进清理；<br>2) **严格保护不变量**：生产 9900（PID 75777）、活动树 `.t/gtc`、当前分支与未提交修改、以及 259 个历史 HEAD 归档引用；<br>3) 彻底移除 389 个历史废弃 worktree 与庞大测试/构建 dump | **物理空间暴增 100% 验收通过！**<br>1) 主仓从 691.54 GB 暴瘦至 **14.72 GB**（归因减少 729.52 GB）；<br>2) 全盘物理可用空间从 101.72 GB 暴增至 **888.18 GB**（**净释放 786.46 GB**）；<br>3) 占用率从 96% 骤降至 **57%**，17 项系统存活验证全绿。 |
| **Team Agent 冷重启故障与 Grok 契约修复（Issue #401）** | 电脑重启后 `team-agent 0.5.128` 报 `unknown physical identity` 死锁，且因 `GROK_BUILD_DESCRIPTOR` 缺少别名导致席位拉起失败 | 1) 向上游框架团队精准举证并立项官方 Issue #401；<br>2) 协助上游对账别名缺失与会话迁移时序；<br>3) 验证上游交付的 `v0.5.129` 二进制，执行 `team-agent migrate` 平滑升级 | **官方闭环并验证 PASS！**<br>上游发布 `v0.5.129`，旧契约数据平滑迁移完成，全队单命令一键拉起恢复（10/10 actions completed），双向通信打招呼实测闭环。 |

---

## §3 P0 / 插队项复盘与教训总结

### 3.1 核心经验与物理教训

1. **上游协议双存储物理边界不可捏造假连续性**：
   - Cursor 将 TUI 会话（`chats/`）与 ACP 会话（`acp-sessions/`）物理隔绝在两个私有数据库中，官方不提供互导通道；
   - **正解**：尊重上游物理隔离，升迁时诚实声明开启新对话并保留终端历史，降级时 100% 原样复原启动参数，同时持久化记忆 ACP 会话 ID 实现重入无缝衔接。
2. **幽灵子进程前台歧义排查**：
   - Cursor ACP 在 `session/new` 后派生了前台子进程 `node index.js worker-server`，导致服务端误判为存在两个 Cursor 终端触发 `ambiguous` 拦截；
   - **正解**：必须深入分析操作系统进程树，将已知的内部服务子进程纳入白名单豁免。
3. **断流毒化栅栏必须兜底快速结算**：
   - 切换失败或终端流意外关闭时，事件被紧急控制帧丢弃；
   - **正解**：`ConversationCenter.onStreamClosed` 必须在非 lost 关闭时立即结算未完成的切换状态，彻底消除 45 秒超时假死。

---

## §4 在途未收尾任务与下阶段计划

1. **官方 PR 审查与合并跟进**：
   - 客户端 PR：[Florious95/corral-app#93](https://github.com/Florious95/corral-app/pull/93)（涵盖 TS 自启持久化、向导取消、Issue #94 修复、Cursor 原地双向转换）；
   - 服务端 PR：[Florious95/corral-serve#48](https://github.com/Florious95/corral-serve/pull/48)（涵盖 Cursor 原地双向转换、方案 B HTTP 极简注入接口 `POST /api/panes/{pane_id}/inject`）；
2. **连接向导 Step 1 深度重构（Issue #92）**：
   - 官方 Issue：[Florious95/corral-app#92](https://github.com/Florious95/corral-app/issues/92)；
   - 规划单 Tailnet 活跃卡片与就地零弹窗连接交互。

---

## §5 运维与外部

- **最新交付文件凭证**：
  * 文件名：`corral-app-cursor-ec279fb.apk`
  * 115 提取码（Pickcode）：**`birig07qd9pmy83ar`**
  * 文件大小：`45,240,065` 字节（约 43.14 MB）
  * 文件 MD5：`ec279fbfa79042a94e317c2cd594ee2d`
  * 115 文件 ID：`3549215202341815615`
- **生产服务状态**：
  * 常驻 PID：**`75777`**（`agentmirrord`，稳定监听 `0.0.0.0:9900`）；
  * 包含特性：参数全保真透传、外壳接管、Issue #94 窗口防误伤、Cursor 原地转换、方案 B HTTP 消息注入；
- **真实物理测试基座**：
  * 本机 Mac：`192.168.31.116` / TS `100.75.207.88` (`macbook-pro-1`)，端口 `9900`；
  * Mac mini：`192.168.31.200` / TS `100.84.14.103` (`alaudamac-mini`)，端口 `9900`。

---

## §6 收尾与环境清理规范（Teardown & Cleanup 100% 达成）

1. **测试模拟器与端口完全清零**：
   - 执行 `adb devices` 验证无挂载设备，测试模拟器已完全关闭；
   - 临时测试端口（`18776`、`18771` 等）已完全释放，无残留监听；
2. **工作树与磁盘彻底清盘**：
   - 391 个历史 worktree 中 389 个已彻底移除并执行 prune，仅保留主仓与当前核心活动特性树 `.t/gtc`；
   - 全盘净释放 786.46 GB 可用空间；
   - 临时清理专家 `cleaner-sol` 已安全退役移除；
3. **工作席位上下文彻底重置（Agent Session Reset）**：
   - 执行席位全量由 Pi 驱动的 GPT 6.1 Sol 承担；
   - **`opus`**：已执行 `reset-agent opus --discard-session`（分配新 Session `b2d46f10...`）；
   - **`developer`**：已执行 `reset-agent developer --discard-session`（分配新 Session `001d9635...`）；
   - **`tester`**：已执行 `reset-agent tester --discard-session`（分配新 Session `fa762a85...`）；
   - **`app-tester`**：已执行 `reset-agent app-tester --discard-session`（分配新 Session `0dfe0a77...`）；
   - **`sol`**：已执行 `reset-agent sol --discard-session`（分配新 Session `7b662f0f...`）；
   - **常驻调度席保护**：`leader`（Pane `%4`）状态机健全，信道 100% PASS。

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
**案卷生效日期**：2026-11-02（最新收尾大一统版）  
**生产版本基线**：PID `75777`（`0.0.0.0:9900`）+ APK `corral-app-cursor-ec279fb.apk`（115 提取码 `birig07qd9pmy83ar`）
