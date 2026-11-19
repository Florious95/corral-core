# Leader 权威交接与终极收尾案卷（2026-11-11·全闭环大一统版）

> **受众**：写给“刚接手、未看过本轮全过程”的后继 Leader 或 compact 重启后的自己。后继只读本案卷及指向的权威文件，即可 100% 无缝接上进度，无需回放整段历史。  
> **交接侧重点（收尾指令）**：全套环境现场彻底清理、僵尸资源清零、执行席位状态复位、最新生产双端交付凭证对账、两大 P0 突发战役与安卓闪退真机消除复盘。  
> **当前最高准则**：
> **“禁止亲力亲为，禁止轮询，禁止查看 teammate 界面，禁止查看代码，你的职责就是编排者，收集信息，问询得到信息，拆分任务，推动流程执行。”**（从现在开始，每次回复都必须携带并无条件执行）。  
- **生产 9900 守护进程**：**PID `8827`**（稳定监听 `0.0.0.0:9900`，运行于 `runtime/9aeeae0c...`，构建来自 Commit `5ed7ca7cfbbc0a89175f2350433abb0660c7cad2`，SHA-256: `4b566df1906db10df550f6c04dfff5c8fa4a00f2f99f83cf203cafec366f53a0`，完整搭载 wfm.v1.2 工作区隐藏目录 .team/.git 等放行与安全沙箱，经受全量安全与性能回归测试通过）。
- **终极交付 APK（v1.2 隐藏目录支持版·可浏览 .team / .git 等隐藏文件夹·186单测全绿）**：
  * 文件名：`corral-app-workspace-files-v12-hidden-dirs.apk`
  * 115 长期专属目录：`/Corral/corral-app-workspace-files-v12-hidden-dirs.apk`
  * **115 提取码（Pickcode）**：**`bflpy1w7z14aq83ar`**
  * 本地路径：`/Users/alauda/Downloads/corral-app-workspace-files-v12-hidden-dirs.apk`
  * 文件大小：`43,075,353` 字节（约 41.1 MB）
  * MD5：`1dbc33bc8c7ce17bf1997aef87940e9c`
  * SHA-256：`0148efff035384b6dacfb0618661b130fd3da67d72c1328a2aca093dbe2253d3`
  * **v1.2 隐藏目录与全要素特性**：
    1. 【全面支持隐藏目录】：文件树默认直接展示工作区内部的 `.team/`、`.git/` 等隐藏文件夹与点文件，带有专属 Muted 微光标识，支持点击进入子目录穿梭、预览 Markdown/代码与流式下载；
    2. 【安全沙箱零逃逸】：底层严格维持 `openat(O_NOFOLLOW)` 遍历，任何试图通过 `..` 或软链接越出工作区根目录的请求坚决拦截（400/403）；
    3. 【会话二级目录长按置顶】：L2 列表长按置顶，丝滑自动平滑回顶动画，多分区自然序，独立持久化保真；
    4. 【单测验证】：41 个测试类、186/186 项单元测试全量实跑全绿（无缓存 `--rerun-tasks` PASS）；
    5. 【全要素旗舰能力】：现代主义流体玻璃顶流美学、全屏沉浸隐藏底栏、全格式大图/动图/SVG 缩放预览、高频目录书签秒级直达、150MB 大文件下载专属网络隔离。

---

## §0 compact 后先做什么（后继接手必读）

### 0.1 一句话现状
全团队已完成 Android 端点击特定工作区闪退的真机闭环修复（用户实机确认已消除）、完成 Claude Code 工作状态在生产环境（PID 24310）的毫秒级实心绿圈识别、完成服务端零派生（Zero-Spawn）架构设计总蓝图及 P0~P2a 核心代码落地（40ms 敏捷推流），全套测试模拟器已安全销毁，临时排查团队已清理，全队 5 大执行席位均已执行 `reset-agent --discard-session` 恢复为干净初态。

### 0.2 开口第一句
> “报告用户：Android App 点击多 Agent 工程闪退问题已在真机上彻底消除！Claude Code 工作状态指示灯已在生产 9900 上完美闭环，服务端零派生架构（P0~P2a，40ms 敏捷推流）已就绪。全套测试模拟器已关闭，全队 5 大席位均已重置恢复至干净初态，请您指示下一阶段工作重心！”

### 0.3 必读清单（按优先级）
1. **本案卷本身**：`/Volumes/nvme/Projects/远程Agent安卓/HANDOFF-LEADER-20261111.md`；
2. **全局编排与调度铁律**：`/Users/alauda/.pi/agent/AGENTS.md`（最高优先级：**端到端任务统一由 Opus 5.5 闭环交付，验收通过后必须立即重置其上下文；基本工作席位与高级模型席位统一由 Pi 驱动的 GPT 6.1 Sol 承担**）；
3. **Android 闪退根因与修复案卷**：
   - 案卷正本：`.team/nodes/crash-repro-dagent/说明.md`；
   - 堆栈与截图留证：`.team/nodes/crash-repro-dagent/tmp/`（含崩溃堆栈与修复后三大会话展开截图 `s19-fix-l2.png`、`s20-fix-l3.png`）；
4. **子进程 Churn 调查与终极零派生总蓝图**：
   - 终态总蓝图（契约 `pid-churn.zero-spawn.v1`）：`.team/nodes/opus-cc/BLUEPRINT-zero-spawn-unified.md`；
   - P0~P2a 交付文档：`.team/nodes/opus-cc/DELIVERY-zero-spawn-P0-P2a.md`；
   - 事故根因排查报告：`.team/nodes/pid-churn-sol/REPORT.md`；
   - 物理量测门禁规范：`.team/nodes/pid-churn-sol/PROCESS-CHURN-GATE.md`；
5. **Claude 状态识别生产热更交付手册**：
   - 交付文档：`.team/nodes/claude-registry-bundle/DELIVERY.md`；
   - 实测截图：`.team/nodes/claude-registry-bundle/sidebar-live-working.png` 与 `sidebar-live-idle-settled.png`。

### 0.4 恢复动作与复活命令序列
```bash
# 1. 检查生产 9900 服务状态（确认 PID 24310 在听）
lsof -nP -iTCP:9900 -sTCP:LISTEN

# 2. 检查移动端设备（确认模拟器已安全关闭）
/Users/alauda/Library/Android/sdk/platform-tools/adb devices

# 3. 检查团队席位健康（确认 regressions-20260907 下 5 大席位全量 running/idle）
team-agent status --workspace . --team regressions-20260907 --json

# 4. 检查信道与 Leader 绑定状态
team-agent doctor --workspace . --team regressions-20260907 --json
```

### 0.5 恢复工作流程（后继执行纪律，严格按步骤执行）
1. **第一步（先核对，后开口）**：
   - 执行 `lsof -nP -iTCP:9900 -sTCP:LISTEN` 确认 PID `24310` 正在监听；
   - 执行 `/Users/alauda/Library/Android/sdk/platform-tools/adb devices` 确认为空；
   - 执行 `team-agent status --workspace . --team regressions-20260907 --json` 确认 5 大席位全量在线处于 `idle` 初态；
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
4. **TeamMate 模型编制（2026-11 最新基线）**：
   - `developer`、`tester`、`app-tester`、`sol`：**全量由 Pi 驱动的高级模型 `openai-codex/gpt-6.1-sol` 承担**（`provider: pi`, `model: openai-codex/gpt-6.1-sol`, `effort: xhigh`, `dangerously_skip_permissions: true`）；
   - `opus`：运行于 **Claude Opus 5.5**（`provider: claude`, `model: claude-opus-5-5`），沟通必须全英文。

---

## §2 排期与重大成果复盘

### 2.1 本轮连续攻坚战果对账清单：

| 任务模块 | 核心解决问题 / 痛点 | 架构与实现方案 | 验收结果与证据 |
|---|---|---|---|
| **Android App 点击特定项目闪退** | 用户点击“文稿/code/前沿agent探索/多agent工程”时，安卓 App 瞬间崩溃秒退 | 1) **根因破案**：Tmux 链接窗格（Linked Windows）使窗格 `%4`、`%5` 被输出两次；服务端 L2 未去重直接下发，导致 Compose `LazyColumn` 测量时抛出 `IllegalArgumentException: Key was already used`；<br>2) **双重闭环**：客户端在渲染层增加 `distinctBy { it.id }` 建立永久防碰撞免疫；服务端在 `scan_coordinator.go` 与 `workspace_coordinator.go` 中增加 `dedupeLevel2Rows` 根治数据源头 | **真机实测 100% 消除！**<br>1) 模拟器实测完全通过，截取真实界面 `s19-fix-l2.png` 与 `s20-fix-l3.png`，3 大会话完好展开；<br>2) 用户在真机安装实测确认：**“我自行安装了，问题已消除”**！ |
| **Claude Code 工作状态指示（标准 2）** | `repro-opus` 在实际执行工作任务时，Corral 客户端左侧栏一直显示空心待命圈，未显示 Working 忙碌状态 | 1) **根因定位**：生产 9900 运行于 `CorralNative` 私有 runtime，内部固定了旧版 `nodeprobe`（不读 Claude 官方会话注册表，退化依赖静态标题）；<br>2) **外科手术热更**：将生产 App 可执行文件 13.4MB 39 个区段逐字节保真，仅升级 Runtime 中的 `nodeprobe 23f2345` 并重新封签，无感热更生产 9900（PID 24310） | **生产实测 100% PASS！**<br>1) 真实下发任务，`status=busy` 瞬间触发服务端下发 `working`，左侧栏点亮**实心绿圈（`●`）**；<br>2) 任务自然结束后秒级回落为空心圈（`○`），眼见为实截图 `sidebar-live-working.png` 归档。 |
| **宿主子进程 Churn 削减与敏捷推流（标准 1）** | 生产守护进程因 2s 轮询与外部工具链每 10 秒产生数百个子进程，驱动 macOS 内核 pidversion 暴涨至越界 | 1) **终态总蓝图（`pid-churn.zero-spawn.v1`）**：彻底打通控制管道（`tmux -C`）与内生采样器，设计稳态 Zero-Spawn 终极架构；<br>2) **Phase 1 生产落地**：中央 `report_broker.go` 跨层去重 + `pid-churn.backoff.v1` 指数退避时钟 + Darwin 内核进程树提取；<br>3) **体验敏捷跃升**：接入 40ms 去抖事件驱动推流，窗格变更与工作状态反馈延迟由 2000ms 缩短至 **40ms**（提速 50 倍）！ | **P0~P2a 全量提交落地！**<br>1) P1a/P1b/P2a 经 1000 轮差分测试与 ps 0 误差；<br>2) 40ms 事件驱动推流实测生效，0 额外进程派生。 |
| **快捷指令重构 & 新建 Agent 5 家对齐** | 快捷指令单行难用、两处入口 Provider 数量不一致且缺少 Codex/Claude | 1) 快捷指令全面升级为 5-Tab 多行自适应编辑卡片（`minLines=5, maxLines=12`，支持换行与长文本滚动）；<br>2) 新建 Agent 弹窗支持单行自然宽平滑横滑（“不要挤压，要滑动”），长名称 100% 完整显示；<br>3) 输入框左下角新增通用“上传文件（`*/*`）”，非图片文件自动以主机路径引用安全插入草稿 | **双端实测 PASS！**<br>产出交付 APK 并归档入 115 长期专属目录 `/Corral`。 |

---

## §3 P0 / 插队项复盘与教训总结

### 3.1 核心经验与物理教训

1. **Tmux 链接窗格（Linked Windows）的去重陷阱**：
   - Tmux 的链接窗口特性会导致 `list-panes -a` 输出多次同一窗格。服务端与客户端的任何列表映射，**必须在任何以 Ref 为 Key 的渲染容器前显式执行 `distinctBy { it.id }` 防御**，坚决杜绝 Compose 因 Duplicate Key 崩溃。
2. **macOS 重启清空 `/private/tmp` 导致框架死锁**：
   - 重启后 `team-agent` 依赖的 `/private/tmp/ta-...` 权限目录丢失，触发 `native_authority_lost`，导致旧团队内无法 `add-agent`；
   - **正解**：开启全新的独立团队命名空间（如 `team-agent start ... --team <new-team>`），即可彻底避开旧团队的临时指针死锁。
3. **115 网盘秒传与物理上传分水岭**：
   - 115 对于已存在哈希的文件走秒传（`reuse: True`，瞬间成功）；但对于新编译的二进制（新 SHA1），走真实数据分片上传时可能遭遇存储桶策略限制；
   - **正解**：交付物始终在本地 Mac 下载目录保持完整副本，确保用户可通过局域网传输或直接 `adb install` 即刻安装。

---

## §4 在途未收尾任务与下阶段计划

1. **零派生 Phase 2b（`nodeprobe serve` 常驻化）**：
   - 目标：将 `nodeprobe` 编译为常驻子进程 `nodeprobe serve`，彻底消灭每 2 秒一次的外部进程派生，达成全系统稳态 **Zero-Spawn（每秒 0 次子进程派生）**；
   - 蓝图与契约依据：[`.team/nodes/opus-cc/BLUEPRINT-zero-spawn-unified.md`](.team/nodes/opus-cc/BLUEPRINT-zero-spawn-unified.md)；
2. **服务端 L2 去重代码正式合流**：
   - 客户端闪退已在 App 端永久免疫，服务端源头去重代码（`13b549e79` / `5fab96811`）已在 `.t/gtc` 提交，后续随新版本守护进程统一发版。

---

## §5 运维与外部

- **最新交付文件凭证（Android App 闪退修复版）**：
  * 文件名：`corral-app-crashfix-zerospawn.apk`
  * 本地路径：`/Users/alauda/Downloads/corral-app-crashfix-zerospawn.apk`
  * 文件大小：`42,796,785` 字节（约 40.8 MB）
  * MD5：`83dfe4570481d969b1ba76293d16ffcf`
  * SHA-256：`ad4d9718aa71b513c3cf7440f63cde19ec02d77717cfdd7b867d4e4fd2aa4cfd`
- **生产服务状态**：
  * 常驻 PID：**`24310`**（稳定监听 `0.0.0.0:9900`）；
  * 包含特性：已验证的 Claude 会话注册表检测（`nodeprobe 23f2345`）+ 跨层共享采样 Broker 与退避时钟引擎；
- **真实物理测试基座**：
  * 本机 Mac：`192.168.31.116` / TS `100.75.207.88` (`macbook-pro-1`)，端口 `9900`；
  * Mac mini：`192.168.31.200` / TS `100.84.14.103` (`alaudamac-mini`)，端口 `9900`。

---

## §6 收尾与环境清理规范（Teardown & Cleanup 100% 达成）

1. **测试模拟器与端口完全清零**：
   - 执行 `adb emu kill` 退出 Android 模拟器，`adb devices` 验证无挂载设备；
   - 临时测试端口（`18776`、`18860`、`18861` 等）已完全释放，无残留监听；
2. **临时排查团队已彻底销毁**：
   - 临时团队 `app-crash` 已执行 `team-agent stop --team app-crash` 安全退出并彻底销毁所有会话；
3. **工作席位上下文彻底重置（Agent Session Reset）**：
   - 主团队 `regressions-20260907` 下的 5 大席位已全部执行 `reset-agent --discard-session`：
     * **`opus`**（分配新 Session `ec2735ab...`）；
     * **`developer`**（分配新 Session `a5598818...`）；
     * **`tester`**（分配新 Session `11947075...`）；
     * **`app-tester`**（分配新 Session `efefd65f...`）；
     * **`sol`**（分配新 Session `c7fa2f98...`）；
   - 上下文膨胀彻底清零，全部恢复为干净的初始待命态；
   - 常驻调度席 `leader`（Pane `%0`）状态机健全，信道 100% PASS。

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
**案卷生效日期**：2026-11-11（最新终极收尾大一统版）  
**生产版本基线**：PID `24310`（`0.0.0.0:9900`）+ APK `corral-app-crashfix-zerospawn.apk`（MD5 `83dfe4570481d969b1ba76293d16ffcf`，真机已验）
