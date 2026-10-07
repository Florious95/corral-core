# Leader 权威交接与终极黄金基线收尾案卷（2026-10-07）

> **受众**：给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。只读本案卷及指向的权威文件，就能 100% 接管工作区，无需回放整段对话历史。  
> **基线状态**：**终极神圣黄金基线 `baseline-20261007-full-tui-ultimate`**（Commit `b2fcb7bae` / PR #66），生产服务端 9900（PID `80993`）稳定常驻，执行席位全量 `--discard-session` 深度重置完毕，测试模拟器与高位测试端口彻底释放。

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
全量 TUI 交互能力主动全适配（Pi Fork/Clone/Dialogs、Grok 真实用量与原生 Weekly 配额进度条）、会话重命名与标题防污染（Issue #65）、触控滑动防积压背压流控（Latest-Wins + input_ack 闸门）、控热降温（关闭 120Hz 呼吸动画）、纯正深黑对齐（#000000 彻底清除深棕色与木纹贴图）、浅色纯白自适应以及全新 Corral 官方桌面图标**全部在真机与黑盒测试中 100% 验证通过闭环**！生产 9900 服务端（PID `80993`）已热更上线，最新权威交付 APK（`231efd2b...`，115 提取码 `ak1kojlmcu7jshtb5`）已上传入库，全流程收尾清理完毕，执行席位处于纯净待命状态。

### 0.2 开口第一句
> “报告用户：全量 TUI 交互能力适配、Grok 真实 Weekly 额度进度条、纯正深黑/浅色纯白自适应、全新官方图标以及 Issue #65 会话重命名与标题防污染已全部完成真实验收并全线通关！终极黄金基线 `baseline-20261007-full-tui-ultimate`（Commit `b2fcb7bae` / PR #66）已打标封存，生产 9900 服务端（PID `80993`）稳定在线，测试环境与执行席位已全量深度重置。跨端交付清单已备齐，随时等待您的下一步战略指示！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261007.md`；
2. **面向 iOS 团队的跨端标准交付总装清单**：
   - 本文 **§4** 中整理的 7 大核心 GitHub Issue 与对应正式 PR 对照表；
   - 官方权威跨端通用契约正本：`docs/contracts/06-native-gui-multi-provider-and-actions-contract.md`；
3. **架构与底层机制核心案卷**：
   - Grok 原生渲染器底层配额算式闭合：`.team/nodes/sol/grok-account-quota-research/NATIVE-RENDERER-CONTRACT.md`；
   - 触控滑动防积压背压流控与 19.5ms 拖尾量化：`.team/nodes/tester/touch-drag-backpressure-20261006/TOUCH-DRAG-BACKPRESSURE-FINAL-ACCEPTANCE.md`；
   - 完备 UI 上下文与 23 张全景真实截图：`.team/contracts/OPUS-UI-COMPLETE-CONTEXT-DOSSIER.md`；
4. **全局团队管理规范**：`/Users/alauda/.pi/agent/AGENTS.md` 与 `/Volumes/nvme/Projects/远程Agent安卓/AGENTS.md`。

### 0.4 恢复动作与复活命令序列
若协作环境、终端会话发生异常，按以下顺序确认或拉起：
```bash
# 1. 检查 Team Agent 核心协调器与节点状态
team-agent status --json

# 2. 若协调器异常，执行自检与修复
team-agent doctor --workspace . --json

# 3. 检查生产 daemon 状态（必须监听全网卡 0.0.0.0:9900）
lsof -nP -iTCP:9900 -sTCP:LISTEN
curl -s http://127.0.0.1:9900/pair/whoami
curl -s http://100.75.207.88:9900/pair/whoami
```

### 0.5 恢复工作流程（后继执行纪律，按步骤确认）
1. **第一步（先核对，后开口）**：
   - 执行 `git status -s` 确认工作树处于 clean 状态；
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `80993`（或最新生产 daemon）处于 LISTEN 状态；
   - 执行 `team-agent status` 确认仅有 4 个核心席位（`developer`, `tester`, `app-tester`, `sol`）且处于 `running / idle`；
2. **第二步（先恢复守护，后推进）**：
   - 若用户安排了自动化长任务，检查周期心跳看门狗状态；当前无活动任务，守护处于待命态；
3. **第三步（恢复期间的禁令）**：
   - **绝对禁止** 亲力亲为编写代码、直接查看代码、轮询或通过 tmux 偷看 teammate 界面；
   - **绝对禁止** 盲目重启生产 9900 守护进程；
   - **绝对禁止** 擅自将 PR #66 合并入 main（需用户真实验收后明确授权）；
   - **绝对禁止** 在未收到用户新指示前擅自开启新分支；
4. **第四步（判“恢复完毕”的标准）**：
   - 工作树 clean、生产 9900 响应 200 OK、4 个核心席位处于 fresh 空闲态、案卷与代码完全对齐；
5. **第五步（恢复时发现与文档不符怎么办）**：
   - 若发现现场状态与文档不符，**以现场客观事实为准**，先通过只读命令查清原因并向用户如实请示，严禁盲目猜想。

---

## §1 身份与不变量（操作铁律）

1. **Leader 编排铁律**：
   - **禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码**；
   - 我的唯一职责就是编排者：收集信息、问询得到信息、拆分任务、推动流程执行；
2. **Teammate 模型调度标准**：
   - **`developer`**：固定开发（`openai-codex/gpt-6.1-sol`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - **`sol`**：复杂根因定位与架构决策（`openai-codex/gpt-6.1-sol`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - **`tester`**：服务端红测、回归与唯一构建（`openai-codex/gpt-6-luna`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
   - **`app-tester`**：自有设备与真实 UI 验收（`openai-codex/gpt-6-luna`，Pi 驱动，`effort: xhigh`，`bypass: true`）；
3. **业务与架构不变量**：
   - **单一连接绝对铁律**：所有对话与控制帧 100% 复用已有 `/ws` 核心连接，严禁开辟第二条 Socket；
   - **状态记忆守卫（`guiReadyOnce`）**：会话一旦成功进入 `gui_ready`，断网重连永远保持在 GUI 错误态重试，严禁破坏性冷切 TUI 触发 ANR；
   - **生产 9900 端口红线**：所有测试严格限制在隔离端口（19905/19985/20035 等），绝对禁止把测试请求或调试 binary 注入生产 9900。

---

## §2 排期与封存令

### 2.1 本轮已彻底闭环完成项（全部通过真实验收）
- [x] **视觉纯正深黑与无木纹清底（全控件落实）**：
  * 彻底清除所有深棕色/暖泥土色混色，全量组件统一为深邃纯黑（`#000000`）；
  * 彻底拔除 `BrushedGrain`、`ImageShader` 仿木纹/横纹贴图；
  * 彻底清除图片删除按钮、断线重试按钮残留的白底；
  * 浅色主题完美自适应纯白冷灰底板与深色文字，消除死板一刀切；
  * 文字对比度极限达 `21:1`，Danger 按压达 `5.01:1`（WCAG AA 全绿通过）；
- [x] **三点菜单无能力项严格物理级隐藏（Hidden）**：
  * Grok 下彻底隐藏 Fork/Rewind 等 Pi-only 选项与任务抽屉旁路入口，0 行渲染，无占位、无置灰、不弹不可用提示；
- [x] **Grok 真实配额与账期数据看板（Weekly Quota Bar 正式点亮）**：
  * 彻底攻克底层 `creditUsagePercent`、真实周账期（`USAGE_PERIOD_TYPE_WEEKLY`）与重置时间映射；
  * 消除“未返回目标配额”占位，实打实渲染出 Weekly 0% 额度动态进度条与本地时区重置时间；
  * 结合 Grok 会话级真实 Token（78,752）与精确 USD 成本（$0.03413736）看板；
- [x] **Issue #65 会话命名与防污染彻底解决**：
  * 三点菜单提供「重命名会话」Dialog，Pi 与 Grok 原生重命名全通；
  * 新建会话标题原子重置为默认名称，消除旧名字滞留；
  * 恢复历史会话切断旧名字跨会话污染覆写，严格恢复目标会话的真实历史标题；
- [x] **Pi Fork / Clone 完整会话分支与克隆控制面**：
  * 支持在指定用户消息前分叉生成新分支并返回草稿；
  * 持久化会话一键无损克隆；空未保存分支克隆友好提示且连接零中断；
- [x] **触控滑动防积压背压流控（手停画停）**：
  * Latest-Wins 单槽合并 + `input_ack` 闸门 + DOWN/UP 保序屏障，松手拖尾时延从 31.5 秒暴降至 19.5 毫秒（提速 1600 倍）；
- [x] **控热降温优化**：
  * 彻底切断历史非活跃工具卡片的 120Hz 永久呼吸动画（`rememberInfiniteTransition`），静止态 GPU/CPU 归零（0.0%）；
- [x] **全新 Corral 官方桌面高清图标无损换装**；
- [x] **会话导出与 Android 系统分享（`Intent.ACTION_SEND`）**；
- [x] **跨端通用契约 06 落盘并推送到远端仓库**。

### 2.2 封存令
**正式确立 `baseline-20261007-full-tui-ultimate`（Commit `b2fcb7bae`）为终极神圣黄金基线，任何后续改动必须以此为底座！**

---

## §3 P0 / 插队项复盘

1. **Issue #65 标题污染与新建未重置缺陷**：
   - 现象：在已有名称的会话中选择恢复历史会话时，旧名字污染目标会话标题；新建会话标题不重置；
   - 根因：服务端回执缺少显式绑定，客户端在切换时未原子清空并切换本地状态；
   - 闭环：三点菜单增加重命名 Dialog；新建会话原子重置；恢复历史以目标历史真实标题为准原子切换，彻底切断污染渗透；
2. **浅色主题被一刀切强黑事故**：
   - 现象：开发在修改纯黑时硬编码了 `dark = true`，导致浅色模式也被强行刷成黑底；
   - 闭环：全面解绑硬编码，动态绑定 `AppTheme.isDark`，将 `(themeId, isDark)` 复合作为记忆缓存 Key，完美实现深色深黑、浅色纯白自适应；
3. **`clone_session` 物理时序秒退**：
   - 现象：在空 fork 分支克隆时，WS 瞬间返回合成失败并关闭连接桥；
   - 根因：官方 Pi 底层对未保存会话有原生拒绝提示，服务端 Bridge 误当成操作崩溃而关闭了健康连接；
   - 闭环：友好透传原生未保存原因，连接零中断保活，持久化会话正常克隆。

---

## §4 面向 iOS 团队的标准交付总装包（核心交付资产）

直接打包以下 **7 大核心 GitHub Issue 体系与对应正式 PR** 交付给 iOS 团队，作为其在 SwiftUI 中对齐开发原生 GUI 的权威参照：

| 序号 | GitHub Issue | 正式 PR | 模块名称 | 核心实现思路与对齐规范 |
|---|---|---|---|---|
| 1 | [#50](https://github.com/Florious95/corral-app/issues/50) | [#53](https://github.com/Florious95/corral-app/pull/53) | 原生 GUI 基础模式与双模切换 | 复用单 `/ws` 协商 `conversation_v1`；双模状态机保持；流式增量 Reducer 与工具卡片基础渲染。 |
| 2 | [#54](https://github.com/Florious95/corral-app/issues/54) | [#53](https://github.com/Florious95/corral-app/pull/53) | 切换报错与占位根除 | 拦截旧 Worker 未知命令；路由解绑静态死锁并在切模前主动请求主机。 |
| 3 | [#61](https://github.com/Florious95/corral-app/issues/61) | [#56](https://github.com/Florious95/corral-app/pull/56) | 彻底废除 wrapper 纯原生桥接 | 废除私有 gui-worker，Tmux 内仅运行 `pi --mode rpc`；内存会话桥 + PTY 底层 `-icanon -echo` 防截断；重启不杀进程。 |
| 4 | [#62](https://github.com/Florious95/corral-app/issues/62) | [#57](https://github.com/Florious95/corral-app/pull/57) | Grok Build CLI 原生接入 | 识别 `grok agent stdio`；Grok ACP (JSON-RPC 2.0) 双向事件映射；动态枚举 4 档模型与思考强度；原生 busy 态跟踪。 |
| 5 | [#55](https://github.com/Florious95/corral-app/issues/55) | [#58](https://github.com/Florious95/corral-app/pull/58) | Pi 历史会话恢复与一键跳转 | 扫描工作区 `~/.pi/agent/sessions/`；同 PID 注入 RPC `switch_session` 无损重放；1500 项有界历史窗口保护。 |
| 6 | [#63](https://github.com/Florious95/corral-app/issues/63) | [#59](https://github.com/Florious95/corral-app/pull/59) | 滑动防积压（手停画停）+ 控热 | Latest-Wins 单槽合并 + `input_ack` 闸门 + DOWN/UP 保序屏障（拖尾从 31.5s 降至 19ms）；切断历史工具卡 120Hz 呼吸动画；tagged teardown 弱网订阅保护。 |
| 7 | [#64](https://github.com/Florious95/corral-app/issues/64) / [#65](https://github.com/Florious95/corral-app/issues/65) | [#66](https://github.com/Florious95/corral-app/pull/66) | 纯黑对齐 + TUI 全量交互 + 会话命名 | 彻底清除木纹贴图；纯黑 `#000000` / 纯白自适应；三点菜单无能力项物理隐藏；Grok Usage 看板与 Weekly 额度进度条；会话重命名与防污染；Pi Fork/Clone；产物导出与系统分享。 |

- **官方跨端通用契约**：[`docs/contracts/06-native-gui-multi-provider-and-actions-contract.md`](docs/contracts/06-native-gui-multi-provider-and-actions-contract.md)（已入库）。

---

## §5 运维与生产状态

### 5.1 生产服务运行状态
- **常驻进程 PID**：**`80993`**
- **二进制 SHA-256**：`b82c03f58589f50d26074f05ee6eedb26173e8456814c78259b8e772ea594dfb`
- **监听端口**：`*:9900 (0.0.0.0:9900 LISTEN)`，支持全网卡与 Tailscale
- **连通性校验**：
  * 本地回环 `http://127.0.0.1:9900/pair/whoami` $\to$ `200 OK`
  * 远程 Tailscale `http://100.75.207.88:9900/pair/whoami` $\to$ `200 OK`
  * WebSocket 支持 `conversation_v1` 与全量 TUI 控制端点

### 5.2 权威交付安装包（终极全通版）
- **产物文件**：`corral-app-real-weekly-b2fcb7b.apk`（对应 Commit `b2fcb7bae`）
- **本地路径**：`/Users/alauda/Downloads/corral-app-real-weekly-b2fcb7b.apk`
- **精确 SHA-256**：**`231efd2b0412512ec5950b03e546fbb368d65f901cd5c613b9d9be2125f1b670`**
- **文件大小**：41,993,969 bytes
- **115 专属提取码**：**`ak1kojlmcu7jshtb5`**

---

## §6 收尾与环境清理规范（Teardown & Cleanup Checklist 100% 达成）

1. **测试模拟器与测试包清理**：
   - Android Emulator 已安全退出，`adb devices` 确认为空；
2. **测试端口与后台进程清理**：
   - 临时测试端口（19905 到 20035）已全部释放；
   - 临时测试 fixture、mock daemon 与临时 tmux socket 已全部销毁；
   - `lsof` 验证仅有生产 `9900`（PID `80993`）在运行；
3. **分支与 Worktree 清理**：
   - 运行 `git worktree prune`，工作树状态完全清洁；
4. **执行席位上下文重置（Agent Session Reset）**：
   - 4 个执行席位（`developer`, `tester`, `app-tester`, `sol`）已全部执行 `--discard-session` 深度重置，清空长任务膨胀上下文，恢复纯净初始态；
   - 🔴 **常驻总控保护**：`leader` 核心调度席未受触碰，宿主与协作会话绝对完好；
5. **临时专家席位彻底永久移除**：
   - 临时分身 `sol-stats`、`dev-export` 与临时专家 `opus` 已全部通过 `remove-agent --from-spec --confirm` 彻底从运行时和配置中永久删除。

---

## §7 安全约束（原文严格保留）

1. **凭据绝对禁现**：
   - 配对 Token、Tailscale AuthKey、私钥及会话凭据严禁在任何日志、截屏、commit 信息或对话中明文输出；
   - 生产启动参数与环境读取必须采用管道式传递，严禁 echo 或落盘；
2. **禁止写 memory**：
   - memory 系统已废止，关键技术沉淀严格写入对应项目的 skill 文件或 `docs/contracts/` 契约文档；
3. **文件传输严禁 SCP**：
   - 必须通过 Git 仓库或专用打包交付物完成，严禁 SCP；
4. **禁止大目录盲目搜索**：
   - 严禁对大目录执行无边界的 grep find，避免 I/O 阻塞；
5. **通知使用规范**：
   - 任何任务达到验收标准需通知用户时，统一直接调用全局命令 `corral-notify "<汇报正文>"`，禁止在全局系统提示词中增加广播指令，杜绝子节点广播风暴。

---

**案卷编制人**：远程Agent安卓 团队 Leader  
**案卷生效日期**：2026-10-07  
**Git 权威基线**：`baseline-20261007-full-tui-ultimate` @ `b2fcb7bae` (clean)
