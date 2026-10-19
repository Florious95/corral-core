# Leader 权威交接与终极收尾案卷（2026-10-19）

> **受众**：写给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。后继只读本案卷及指向的权威文件，即可 100% 无缝接上进度，无需回放整段历史。  
> **当前交付基线**：
> - **服务端生产运行**：生产 9900 守护进程（**PID `7912`**），二进制 SHA-256 **`daa7db5b9d01c49701183b7de5dfd77ac3f40f6670b6212414d094bc50a81e50`**（同源 Commit `5e9ce4781`，支持 Symlink 软链接技能安全跟随与即停递归）。
> - **客户端已真实验收**：`corral-app-option1-autocomplete-8efdddb.apk`（115 提取码 **`d1rygpb1c4idsx2so`**，SHA-256 **`8efdddb6ae3581330d8055aa5280dd539f492cf9e1722eb4ac9f9588caf53a10`**，**用户真机实测确证：“上面功能没有问题”！**）。  
> - **代码 PR 归档**：
>   * PR #87：`fix(autocomplete): discover shared skills and match names only`（Commit `5e9ce4781` server + `b40d9e2d6` client）；
>   * PR #86：`perf(gui): bound long-history loading and isolate live transport`（Issue #85 GUI 大上下文秒开与断连修复）；
>   * PR #84：`feat(termview): solve row folding with proven whole-plane scroll steps`（Issue #84 G1A GPU 阻尼滑行）。  
> **团队状态**：测试模拟器全部安全退出，4 个工作席位（`developer`, `tester`, `app-tester`, `sol`）已执行 `reset-agent --discard-session` 恢复纯净初态，`leader`（Pane `%65`）通信信道 100% 畅通。

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
系统刚刚连续完成了两大战略级痛点攻坚并经用户真机验收：
1. **Issue #87（统一自动补全与多 Provider 技能发现）彻底攻克并真机验收通过**：用户真机确证打 `/team` 不再误弹“准则”快捷短语，主机符号链接技能 `~/.agents/skills/team-agent` 被 100% 成功识别并原生插入 `/skill:team-agent `，用户裁决：**“上面功能没有问题，收尾”**！生产 9900 服务端（PID `7912`）与客户端（`8efdddb`）已双端同步上线；
2. **Issue #85（GUI 大上下文长历史会话秒开与断连修复）彻底攻克**：首屏报文由 8.38 MB 暴降至 58 KB（降幅 99.3%，10 倍历史下 $\Delta = 0$ 增量），WS 实时流峰值仅 605 字节，彻底消灭了长历史下的 Pong 饥饿断连。

当前处于**Issue #87 真实验收通过、生产与客户端双端闭环、各席位已彻底清理重置**的稳态节点。

### 0.2 开口第一句
> “报告用户：Issue #87 统一自动补全与技能发现重构已完成真机实实验收（打 `/team` 精准召回 `team-agent`，彻底切除‘准则’误伤）！生产 9900 服务端（PID `7912`）稳定运行，Release APK（`8efdddb`，提取码 `d1rygpb1c4idsx2so`）已在网盘就绪，PR #86 与 PR #87 已规范建立。全团队工作节点已完成清理重置，请指示下一阶段工作重心！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261019.md`；
2. **Issue #87 架构与调研案卷**：
   - 统一自动补全契约：`.team/nodes/slash-autocomplete-sol/UNIFIED-AUTOCOMPLETE-SPEC.md`；
   - 现行缺陷复盘案卷：`.team/nodes/slash-autocomplete-sol/CURRENT-DEFECT-AUDIT.md`；
   - Sol 架构签署放行回执：`.team/nodes/slash-autocomplete-sol/review-v3/REVIEW.md` 与 `SIGNATURE.json`；
   - 生产替换与部署实证：`.team/nodes/slash-autocomplete-sol/incident-20261019/REPORT.md` 与 `live-catalog-receipt.json`；
3. **Issue #85 架构与验收案卷**：
   - 大上下文秒开与隔离契约：`.team/nodes/issue85-astra/ROOT-CAUSE-AND-SPEC.md`；
   - 官方 Pi Manager E2E 验收收据：`.team/nodes/tester/issue85/native-e2e/REAL-MANAGER-E2E-RECEIPT.json`；
4. **团队协作准则**：`/Users/alauda/.pi/agent/AGENTS.md` 与 `/Volumes/nvme/Projects/远程Agent安卓/AGENTS.md`。

### 0.4 恢复动作与复活命令序列
```bash
# 1. 检查 Team Agent 节点与健康状态
team-agent status --json

# 2. 检查信道与 Leader 绑定状态（当前 Leader 绑定 %65）
team-agent doctor --workspace . --comms --json

# 3. 检查生产 daemon 状态（必须监听 0.0.0.0:9900，PID 7912）
lsof -nP -iTCP:9900 -sTCP:LISTEN
shasum -a 256 /Volumes/nvme/Projects/远程Agent安卓/.team/production/deployment-9900-p0-017836a4/agentmirrord
# 校验 SHA 必须为：daa7db5b9d01c49701183b7de5dfd77ac3f40f6670b6212414d094bc50a81e50
```

### 0.5 恢复工作流程（后继执行纪律，按步骤确认）
1. **第一步（先核对，后开口）**：
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `7912` 处于 LISTEN 状态；
   - 执行 `/Users/alauda/Library/Android/sdk/platform-tools/adb devices` 确认无遗留的模拟器；
   - 执行 `team-agent doctor --workspace . --comms --json` 确认信道 pass；
2. **第二步（恢复期间的禁令）**：
   - **绝对禁止 亲力亲为编写代码、直接查看代码、轮询或通过 tmux 偷看 teammate 界面**；
   - **绝对禁止 擅自调用高单价模型 Astra（Astra 属于高单价模型，除用户明确同意外绝对禁止使用）**；
   - **绝对禁止 向 `opus` 发送任何消息（如无用户明确指令，严禁联系 opus）**；
   - **绝对禁止 启动后台 AVD 模拟器**；
3. **第三步（判“恢复完毕”的标准）**：
   - 生产 9900 响应正常，各工作席位处于 fresh 空闲态，PR #86 & #87 状态对齐。

---

## §1 身份与不变量（怎么干活的铁律）

1. **Leader 编排铁律**：
   - **禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。从现在开始，你每次回复都得把这个准则重新打印一遍，在回复里面重新打印一遍。**
   - 🔴 **禁止轮询禁令**：严禁反复通过 tmux 抓屏轮询执行席位，轮询毫无意义且疯狂浪费上下文；一切依靠 `team-agent inbox leader` 消息驱动！
2. **Teammate 团队模型编制与调度纪律**：
   - **`sol`**：常驻高级模型（`openai-codex/gpt-6.1-sol`，Pi 驱动，额度充沛，负责复杂根因定位、架构设计与审查）；
   - **`developer`**：固定开发（`openai-codex/gpt-6.1-sol`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - **`tester`**：唯一构建与全量无缓存回归（`openai-codex/gpt-6-luna`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - **`app-tester`**：真实设备与界面验收（`openai-codex/gpt-6-luna`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - 🔴 **Astra 席位禁令**：**Astra 属于高单价模型，除用户明确同意外，绝对禁止使用！** 当前已将其从团队注销移除；
   - 🔴 **Opus 席位禁令**：未经用户本人明确指令，**全团队绝对禁止向 opus 发送任何消息**。

---

## §2 排期与重大成果复盘（全生命周期闭环）

### 2.1 本轮连续攻坚成果对账清单：

| 任务编号 / 成果 | 核心问题 / 痛点 | 实施架构与解决路径 | 状态与核验证据 |
|---|---|---|---|
| **Issue #87（统一自动补全与多 Provider 技能发现）** | 1) 打 `/team` 误伤弹出“准则”快捷短语；<br>2) 真实符号链接技能 `~/.agents/skills/team-agent` 完全搜不出来 | 1) 客户端重构 `SlashCandidates.kt`，彻底切除对快捷短语正文的全文检索，仅匹配 Name；<br>2) 服务端重构 `resources.go`，支持授权符号链接跟随、`SKILL.md` 即停递归保护 1024 预算、YAML 折叠与父目录名兜底；<br>3) 极薄语法适配：Pi (`/skill: `), Codex (`$`), Claude/Grok (`/`) | **真机实测 100% 验收通过！** 用户裁决：“上面功能没有问题，收尾”。生产 9900（PID 7912）已平滑上线，APK `8efdddb`（提取码 `d1rygpb1c4idsx2so`），PR #87 开启 |
| **Issue #85（GUI 大会话秒开与断连修复）** | 打开大量思考卡片与连续数十次 ToolCall 的长会话时：1) 加载很久 2) 频繁断连 | 1) 独立已认证 HTTP 端点 `POST /conversation/history` + `conversation_window_v1` 协议协商，首屏限制在 40 项且 $\le 64$ KiB；<br>2) 彻底切除 WS 上的巨型历史回放，WS 通道峰值仅 605 字节，心跳毫秒保活；<br>3) 固定 16 位 Hex 定位编码，10 倍前缀下 $\Delta = 0$ 字节；<br>4) 客户端显式 Gap 呈现与视口 Anchor 锁 | **全链路 100% 全绿出包！** 官方 Pi Manager（`1.3.0` + `tmux 3.7c`）E2E 实测全绿，全量 1274 项单测 0 新增失败，PR #86 开启，APK `2f9c413`（提取码 `d18jv3pt99itix2so`） |
| **Issue #84 / G1A（GPU 阻尼滑行复活）** | 回退 Opus 846 后 Cursor 线性平滑滑行消失，退化为生硬硬跳跃 | 全面吸收 Opus 846 的 `Critically Damped Ease` 临界阻尼动画引擎，由全平面刚体对应替换 80% 猜 band 算法，底层由 G0 原子同步（`core-terminal .2`）严格保底防混代撕裂 | **已出包并开 PR #84！** 38/38 专项全绿，18,000 步压力测试 0 折叠，APK `bd986dd`（提取码 `akxi57napifeyhtb5`） |
| **Issue #80（服务端零 Fork 持久化常驻控制流）** | TUI 模式长历史滑动极度卡顿（每滚轮 2 个 tmux 子进程导致 CPU 100% 排队） | 建立基于常驻 `tmux -C` 的内存级持久化控制通道（`Persistent Control Transport`），切除子进程 fork | **生产稳定常驻（PID 7912 完好继承）**。用户真机实测确证：“比之前好了，其他的会话流畅很多” |

---

## §3 P0 / 插队项复盘与教训总结

### 3.1 本轮插队重大项
1. **Issue #85（GUI 大会话卡顿与断连）**：
   - **死因**：单次 WebSocket 强推 8.38 MB 巨帧独占写锁，导致 Pong 心跳被活活饿死超 3~5 秒，触发长连接断开并锁死输入框；
   - **教训**：长连接管道必须与大文件/大历史传输彻底解耦，WS 仅走轻量实时流，历史必须走独立 HTTP 端点。
2. **Issue #87（自动补全“准则”误伤与 `team-agent` 搜不出）**：
   - **死因 1**：客户端拿用户输入的 `/team` 去对用户本地快捷短语的长篇正文全文做模糊匹配；
   - **死因 2**：服务端遍历技能目录时盲目跳过所有软链接（Symlink），导致主机的 `team-agent -> ~/.claude/skills/team-agent` 被静默丢弃；
   - **死因 3（部署错配）**：客户端出包后，生产 9900 服务端此前仍运行在旧 PID 61990（旧版本代码），导致客户端连上后依旧返回空列表；
   - **教训**：涉及双端交互的功能，必须确保生产服务端与客户端**双端同步部署对齐**后再交付用户真机检验！

---

## §4 在途未收尾任务与下一阶段计划

1. **PR 归整与并线合流（下阶段第一项工作重点）**：
   - **PR #87**：`fix(autocomplete): discover shared skills and match names only`（基于 PR #86，待合并）；
   - **PR #86**：`perf(gui): bound long-history loading and isolate live transport`（基于 PR #84，待合并）；
   - **PR #84**：`feat(termview): solve row folding with proven whole-plane scroll steps`（基于基线 `4ee4d1a76`，待合并）；
   - **执行路径**：待用户裁决后，依次执行 PR #84 $\to$ PR #86 $\to$ PR #87 的顺序合流并入 main 分支，并同步远端 `corral-serve`。
2. **生产环境维护**：
   - 生产 9900 端口持续由 PID `7912` 稳健运行，持有全部零 Fork 与 Symlink 技能发现能力。

---

## §5 运维与外部

- **生产服务状态**：
  * 常驻 PID：**`7912`**（监听 `0.0.0.0:9900`）；
  * 二进制路径：`/Volumes/nvme/Projects/远程Agent安卓/.team/production/deployment-9900-p0-017836a4/agentmirrord`；
  * 二进制 SHA-256：`daa7db5b9d01c49701183b7de5dfd77ac3f40f6670b6212414d094bc50a81e50`；
  * 热替换工具：`sh tools/swap-prod-daemon.sh <新二进制路径>`；
- **115 CLI 上传工具**：`~/.pi/agent/skills/115-cloud-cli/scripts/115-cli upload <本地文件> / --json`；
- **手机系统推送工具**：`corral-notify --title "..." --level "success" "..."`。

---

## §6 收尾与环境清理规范（Teardown & Cleanup 100% 达成）

1. **测试环境与运行时资源清理**：
   - **移动端模拟器**：`adb devices` 验证无任何挂载模拟器，后台 0 QEMU / SwiftShader 进程；
   - **冗余测试端口**：`lsof` 验证仅有生产 9900（PID `7912`）正常监听，所有临时测试端口已完全释放；
   - **宿主机环境极佳**：CPU 负载平稳，无僵尸进程残留；
2. **分支与 PR 清理归整**：
   - PR #86 与 PR #87 均已规范建立，关联 Issue #85 与 Issue #87，无悬挂遗留的分支死锁；
3. **工作席位上下文彻底重置（Agent Session Reset）**：
   - 已对 4 个任务型工作席位执行了重置命令：
     * `developer`：已重置，会话 ID `c362a8db...`；
     * `tester`：已重置，会话 ID `fe2f4f01...`；
     * `app-tester`：已重置，会话 ID `7b787a5c...`；
     * `sol`：已重置，会话 ID `c6f77054...`；
   - 🔴 **绝对排除常驻角色**：核心调度席 `leader`（Pane `%65`）保持完好，状态机持续在线；
   - 🔴 **高单价模型清零**：Astra 席位已被彻底注销移除，无任何违规调用。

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
**案卷生效日期**：2026-10-19  
**Git 基线**：Commit `b40d9e2d6faa1858209127a9f0e4c1f405d2d247` (PR #87)
