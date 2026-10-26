# Leader 权威交接与终极收尾案卷（2026-10-25·深夜终极版）

> **受众**：写给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。后继只读本案卷及指向的权威文件，即可 100% 无缝接上进度，无需回放整段历史。  
> **交接侧重点（收尾指令）**：全套环境现场彻底清理、僵尸资源清零、执行席位状态复位、最新生产双端交付凭证对账、未竟真机反馈与后续演进路线。  
> **当前最高准则**：
> **“禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。”**（从现在开始，每次回复都必须携带并无条件执行）。  
> **生产运行基线**：
> - **生产 9900 守护进程**：**PID `88408`**（`agentmirrord-v6`，参数 100% 原封不动透传 + 外壳接管支持），稳定监听 `0.0.0.0:9900`。
> - **最新交付 APK（含 TS 自启防抹除持久化、向导右上角取消、Back 手势修复、半透明纯图标切换键、原封不动参数透传）**：
>   * 文件名：`corral-app-ts-persist-df231a4.apk`
>   * **115 网盘提取码**：**`e5p9wvb56hvafzw2p`**
>   * 文件大小：`44,343,746` 字节（约 42.29 MB）
>   * MD5：`df231a4c5f924c638406a2ce866b6d08`
>   * SHA-256：`00121ac52b821fa8494d13475764f12b3701e84d0a56db4978bc8993ddc67c63`
>   * 115 文件 ID：`3548207981004850803`

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
今天连续攻坚并交付了三大战役：
1. **Claude Code 工作状态指示不清彻底治本**：通过接入 Claude 原生 `~/.claude/sessions/<pid>.json` 实时会话注册表（`busy=working`，`idle=idle`），彻底解决了在 tmux 下标题被静态化为 `✳` 导致永远误判为 `idle` 的问题，用户真机验收通过（服务端 PR #47，nodeprobe PR #114）；
2. **全量 GUI ↔ TUI 无条件双向自由转换**：打破了“必须由新增 Agent 创建才能有 GUI”的狭隘枷锁，基于 Native 纯原生主干（c6182b570）完成多主机（b715f10ed）合流，攻克了内核级前台进程组放行（55 个 bash 外壳老终端全部翻绿）、多会话目录最新活跃绑定、原封不动启动参数全保真透传、Team Agent 脚本外壳退出陷阱接管以及客户端时序死锁弹窗消除（交付 `agentmirrord-v6` 与 `corral-app-v6-unmodified-args-35fef0.apk`）；
3. **连接向导 Step 1 深度重构立项**：完成单网络清晰卡片 + 就地零弹窗连接的架构设计，正式建立官方 Issue：[**corral-app Issue #92**](https://github.com/Florious95/corral-app/issues/92)。

### 0.2 开口第一句
> “报告用户：全量 GUI ↔ TUI 双向无缝转换、启动参数 100% 原封不动透传、外壳退出陷阱接管、以及半透明纯图标切换键已全部完成并在生产 9900（PID 88408）与 115 网盘（`corral-app-v6-unmodified-args-35fef0.apk`，提取码 `e5p47o2cyfm76zw2p`）上线交付！全套测试环境已彻底清理收尾，请您真机验收或指示下一阶段工作重心！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261025.md`；
2. **全局编排与调度铁律**：`/Users/alauda/.pi/agent/AGENTS.md`（最高优先级：**端到端任务统一由 Opus 5.5 闭环交付，验收通过后必须立即重置其上下文**）；
3. **双向转换权威技术案卷**：
   - 事实基石案卷：`.team/nodes/gui-tui-conversion/FACTUAL-DOSSIER.md`；
   - 盲测设计方案：`.team/nodes/gui-tui-conversion/TEST-DESIGN.md`；
   - 变异外壳接管与参数保真说明：`.team/nodes/gtc-seat-conversion/说明.md` 与 `.team/nodes/claude-activity/说明.md`；
4. **待办新特性立项正本**：
   - 连接向导 Step 1 重构：`https://github.com/Florious95/corral-app/issues/92`。

### 0.4 恢复动作与复活命令序列
```bash
# 1. 检查生产 9900 服务状态（确认 PID 88408 在听）
lsof -nP -iTCP:9900 -sTCP:LISTEN

# 2. 检查移动端设备（确认模拟器已安全关闭）
/Users/alauda/Library/Android/sdk/platform-tools/adb devices

# 3. 检查团队席位健康（确认 grok-4.7 节点在线，opus 处于新会话初态）
team-agent status --json

# 4. 检查信道与 Leader 绑定状态（当前 Leader 绑定 %65）
team-agent doctor --workspace . --comms --json
```

### 0.5 恢复工作流程（后继执行纪律，严格按步骤执行）
1. **第一步（先核对，后开口）**：
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `88408` 正在监听；
   - 执行 `/Users/alauda/Library/Android/sdk/platform-tools/adb devices` 确认为空；
   - 执行 `team-agent doctor --workspace . --comms --json` 确认信道 pass；
2. **第二步（恢复期间的铁律禁令）**：
   - **绝对禁止 亲力亲为编写代码、直接查看业务代码、轮询或通过 tmux 偷看 teammate 界面**；
   - **绝对禁止 任何形式的 sleep 轮询或反复主动检查收件箱（纯被动事件驱动）**；
   - **绝对禁止 未经用户明确许可擅自重启生产 9900 守护进程或修改已有上线配置**；
3. **第三步（判“恢复完毕”的标准）**：
   - 各工作节点处于 fresh 空闲态，模型均为 `grok-4.7`（Opus 5.5 随时待命），信道检测 pass，可以开始接受用户的新指令。

---

## §1 身份与不变量（怎么干活的铁律）

1. **Leader 编排铁律（每次回复必带，一字不差）**：
   - **禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。**
2. **端到端闭环与 Opus 5.5 调度铁律（AGENTS.md 新增最高指令）**：
   - 所有端到端任务点统一由基于 Claude Code 开启的 Opus 5.5（`claude-opus-5-5`）负责闭环交付，其余节点协同配合进行代码工程探索与测试；
   - 此处的“端到端”严格指“开发与测试循环完全验收通过”（测试发现问题直接交由 Opus 5.5 修复至确认无误）；
   - **任务彻底通过验收闭环后，必须立即重置 Opus 5.5 的会话上下文（`reset-agent opus --discard-session`）**！
3. **绝对封杀 sleep 轮询反模式**：
   - 严禁使用任何 `sleep` 或循环调用 `team-agent inbox` 试图等待结果；
   - 任务一旦派发完毕，**当次回合立即停止、立刻交出控制权**；
   - 纯被动响应：所有 Teammate 消息均由 Harness 自动注入会话中，未收到消息前保持绝对静默；
4. **TeamMate 模型编制**：
   - `developer`、`tester`、`app-tester`、`sol`：全量运行于 **Grok 4.7**（`provider: grok`, `model: grok-4.7`, `bypass: true`）；
   - `opus`：运行于 **Claude Opus 5.5**（`provider: claude`, `model: claude-opus-5-5`），沟通必须全英文。

---

## §2 排期与重大成果复盘

### 2.1 本轮连续攻坚战果对账清单：

| 任务模块 | 核心解决问题 / 痛点 | 架构与实现方案 | 验收结果与证据 |
|---|---|---|---|
| **Claude Code 工作状态指示（PR #47 / #114）** | 在 tmux 下由于 Claude 源码内部 `tengu_static_title_under_mux` 开关，标题恒为 `✳`，被旧规则误判为 `idle`，导致工作状态全盲 | 1) 切换至 Claude Code 原生 `~/.claude/sessions/<pid>.json` 实时会话注册表通道（`busy=working`，`idle=idle`）；<br>2) 语料库增加 `claude/versions` 纯路径段匹配，兼容独立安装版；<br>3) 无注册表时防御性退回标题规则 | **真机实测 100% 验收通过！**<br>用户手机真机实测确认 Opus 的工作与空闲状态显示完全正确！14 处真实 tmux 面板 A/B 盲测 100% PASS！ |
| **全量 GUI ↔ TUI 双向无缝转换（核心攻坚）** | 1) 过去 GUI 被限制在“新增 Agent”，大量普通 TUI 无法切 GUI；<br>2) GUI 转回 TUI 时因通道提前关闭报“主机未确认”；<br>3) 老 TUI 报“目录下有多个 Pi 会话被写入”；<br>4) 报“同目录下有其他 Pi 进程在运行”；<br>5) 右上角按钮文字过长遮挡突兀；<br>6) 55 个被 bash 包装的老终端被 gate 误拦；<br>7) 复杂参数 Agent 报错无法转换；<br>8) 外壳退出陷阱导致 `grok_dev` 死亡消失；<br>9) 转换失败时客户端“正在切换会话模式…”永久死锁 | 1) **底座升级**：基于 Native 纯原生主干（c6182b570），完整吸纳多主机（b715f10ed）、#89 修复与全新品牌图标；<br>2) **内核级放行**：通过 macOS `sysctl` 穿透至内核前台进程组，55 个被 bash 包装的老终端全部翻绿（`gate=pass`），零 exec 开销；<br>3) **会话智能绑定**：废除死板多会话拦截，自动绑定当前目录下最新被更新且活跃的 SessionID；<br>4) **铲除同伴拦截**：废除同目录其他 Pi 进程拦截闸门，真实多 Agent 并发场景秒级独立识别；<br>5) **视觉极简重塑**：右上角切换键重构为 24dp 纯双向图标，带 50% 半透明毛玻璃质感，36dp 触控区对齐主机标签；<br>6) **参数 100% 原封不动透传**：Pi 与 Grok 启动命令行 100% 保持原始词序与字面值全量透传（原样保留 `--model`、`--rules`、`--extension` 等所有未知参数）；<br>7) **外壳接管器（`native_script.go`）**：采用 `respawn-pane -k` 原样重载守护脚本环境，仅替换内部运行时，彻底消灭 `[team-agent worker] pi exited with 0` 陷阱；<br>8) **强制结算消除死锁（`settleSwitch`）**：客户端即使在流提前断开时也能强制秒级结算，立即关闭 Loading 遮罩，绝不卡死屏幕 | **双端全量交付上线！**<br>1) 生产服务 `agentmirrord-v6`（PID 88408）在线稳健监听；<br>2) Android APK `corral-app-v6-unmodified-args-35fef0.apk` 已在 115 交付（提取码 `e5p47o2cyfm76zw2p`）；<br>3) 模拟器盲测实测证实：裸终端升迁 GUI、带种子标记与历史卡片流完整继承、取消防御、极速连击平稳收敛全绿通过！ |
| **连接向导 Step 1 深度重构（Issue #92）** | 现有 Step 1 固定填 Token，缺乏状态感知；多 TS 网络在移动端会导致高能耗与发热 | 1) 明确移动端单 TS 活跃网络的物理黄金架构；<br>2) 设计已入网卡片（展示 100.x.y.z IP 与状态）+ 断开切换选项；<br>3) 未入网时就地露出输入框零弹窗连接；<br>4) 建立官方客户端 Issue #92 | **GitHub Issue #92 已建立！**<br>后续排期就绪。 |

---

## §3 P0 / 插队项复盘与教训总结

### 3.1 本轮连续攻坚踩坑与物理教训

1. **教条式“白名单与对等适配”的大败局（用户的深刻纠偏）**：
   - **教训**：前期在做参数映射时，自作聪明地去挑选“认识的参数”并试图进行所谓的“等价转换”，对不认识的参数直接报错拒绝；用户一语道破天机：“这个命令，你们不能说当前有哪些参数，然后就对等适配哪些参数，而是原封不动！”
   - **正解**：系统底层必须无条件遵循【100% 原封不动（AS-IS）】法则，原始参数序列原汁原味透传，绝不做主观审查与剪裁。
2. **客户端事件消费流的时序死穴（“正在切换会话模式…”永久卡死）**：
   - **现象**：服务端返回了 `ok=false`，但用户手机屏幕被死死定在 Loading 遮罩中无法动弹；
   - **根因**：服务端在拒绝转换后立即关闭了 stream（`conversation_closed`），客户端的 `ConversationHub.drain` 发现 ref 已经没有关联 view，就把后续赶来的拒绝应答帧当作孤儿事件丢弃了，导致 UI 永远等不到应答包；
   - **正解**：必须引入 `settleSwitch` 旁路强制结算机制，只要带有切换 ID，无论 stream 处于何种状态，都必须秒级收起弹窗，恢复交互。
3. **Team Agent 守护脚本的外壳退出陷阱**：
   - **现象**：切换 `5090-Qwen` 下的 `grok_dev` 时，面板卡死并在 App 上彻底消失；
   - **根因**：Team Agent 的子节点外层包裹着 `sh -lc '...; pi ...; while :; do sleep 3600; done'`。之前的代码向终端盲发指令，内部 Pi 一旦退出，外壳直接落入 `sleep 3600` 死循环休眠，面板被判死；
   - **正解**：通过静态脚本反解器 `native_script.go` 提取核心命令，采用 `respawn-pane -k` 原样重载外壳环境，仅替换内部运行时为 RPC，外壳不退、环境不丢、守护不中断。
4. **Grok 席位通信死锁（MCP 僵尸握手残留）**：
   - **现象**：Leader 提示消息 accepted，但 Grok 席位终端毫无反应；
   - **根因**：Grok 席位上一轮任务完成后其 MCP 服务进程退出，但框架未清理 `.team/runtime/mcp-handshakes/` 下的旧 json 文件；当新信件到达时，协调器探测到旧 PID 已死，误判为 MCP 未就绪，将信件打入无限期挂起（`delivery.deferred_mcp_handshake`）；
   - **处置**：彻底删除残留的 stale json 文件并重置席位，死锁瞬间破除。

---

## §4 在途未收尾任务与下阶段计划

1. **真实多会话老终端最终实测收敛**：
   - 当前最新服务端 `agentmirrord-v6`（PID 88408）与最新 APK（`corral-app-v6-unmodified-args-35fef0.apk`）已在生产就绪；
   - 待用户在手机端覆盖安装并针对 `通用问题对话-chat`（`123`）及 `5090-Qwen` 下的 `grok_dev` 节点进行最终真机验收；
2. **代码合流并线与分支推送（PR 归整）**：
   - 当前核心代码位于工作树 `/Volumes/nvme/Projects/远程Agent安卓/.t/gtc`（分支 `feat/gui-tui-conversion`）；
   - 待真机实测完全无误后，由 Leader 统一执行 commit 归整，并通过 `tools/mirror-pr.sh` 与 `tools/mirror-pr-serve.sh` 推送远端开设官方 PR；
3. **下阶段功能攻坚：连接向导 Step 1 深度重构（Issue #92）**：
   - 按照已建立的 [corral-app Issue #92](https://github.com/Florious95/corral-app/issues/92) 规格，实现单 Tailnet 状态卡片展示、就地零弹窗连接、断开/切换网络与 400ms 防误触跳过。

---

## §5 运维与外部

- **最新交付文件凭证**：
  * 文件名：`corral-app-ts-persist-df231a4.apk`
  * 115 提取码（Pickcode）：**`e5p9wvb56hvafzw2p`**
  * 文件大小：`44,343,746` 字节（约 42.29 MB）
  * 文件 MD5：`df231a4c5f924c638406a2ce866b6d08`
  * 文件 SHA-256：`00121ac52b821fa8494d13475764f12b3701e84d0a56db4978bc8993ddc67c63`
  * 115 文件 ID：`3548207981004850803`
- **生产服务状态**：
  * 常驻 PID：**`88408`**（`agentmirrord-v6`，监听 `0.0.0.0:9900`）；
  * 二进制 MD5：`8dd1055d9139ef388fe1daa8c1d157b0`；
  * 二进制 SHA-256：`649b9e31f6fa680d0bd6dc3f7d9ed9043cd60fb51be9c54453be3ca052e95181`；
- **真实物理测试基座**：
  * 本机 Mac：`192.168.31.116` / TS `100.75.207.88` (`macbook-pro-1`)，端口 `9900`；
  * Mac mini：`192.168.31.200` / TS `100.84.14.103` (`alaudamac-mini`)，端口 `9900`。

---

## §6 收尾与环境清理规范（Teardown & Cleanup 100% 达成）

1. **测试模拟器与端口完全清理**：
   - 执行 `adb devices` 验证无挂载设备，测试 AVD（`agentmirror_test_b`）已完全退出；
   - 临时测试端口 `18771` 已完全释放，无残留监听；
   - 测试临时创建的独立 tmux socket（`/private/tmp/tmux-501/gui-tui-accept`）已执行 `kill-server` 彻底销毁，磁盘无遗留 socket；
2. **工作席位上下文彻底重置（Agent Session Reset）**：
   - **`opus`**：已执行 `reset-agent opus --discard-session`（分配了全新纯净 Session `9622a7e4-ad2c-4ce1-a13b-acf2cf6c17ab`），零历史包袱；
   - 通用工作席位（`developer`、`tester`、`app-tester`、`sol`）处于稳定 idle 态；
   - **常驻核心调度席保护**：`leader`（Pane `%65`）状态机健全，信道 100% PASS；
3. **生产服务稳健常驻**：
   - 生产端口 9900 守护进程（PID `88408`）稳定运行，单实例 pidfile 锁完好。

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
**案卷生效日期**：2026-10-25（终极收尾版）  
**生产版本基线**：`agentmirrord-v6`（PID 88408）+ `corral-app-v6-unmodified-args-35fef0.apk`
