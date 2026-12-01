# 托管工作进程在原面板内被替换，失败时面板保留可见 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 原地替换而不是关掉面板再新开窗口：面板 id、socket 与工作目录保持不变，手机上已有的引用和分组不会跳动。
2. 先把 `remain-on-exit` 设为 `on` 再发 SIGTERM：旧进程退出后面板以"已死"状态留在原地，替换失败时用户仍能看到它，而不是面板凭空消失。代价是：只有成功路径才会把 `remain-on-exit` 恢复为原值；任何一步失败后它会一直保持 `on`。这与契约注释"失败时保留可见的死面板"一致，但用户原来的退出策略在失败后不会被还原。
3. 等待旧进程彻底退出（面板已死、进程号不存在、旧 IPC socket 已删除）后才 respawn，上限 8 秒，每 50 毫秒查询一次：避免旧进程的清理逻辑删掉新进程的 socket。
4. 在 tmux 读不到进程目录时用面板选项 `@corral_cwd` 记住工作目录，供发现层把等待重启的面板归回原工作区。

## 代码对照 / Contradictions

本契约没有任何单元见证：在 bridge 与 api 包的测试中（有界检索）没有用例调用原地替换或记住工作目录这两个函数；唯一的生产调用方是会话模式升级处理（server/internal/api/conversation_upgrade.go:149@f41ed2682），它同样没有测试。以下 `@contract` 注释中的声明因此全部是未经运行验证的声明：

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/bridge/replace_pane.go:5 "@post old process exits before respawn; the socket/pane/cwd are unchanged" | replace_pane.go:54-77@f41ed2682 轮询直到面板已死、进程不存在、旧 IPC 路径不存在才 respawn；读代码相符，无运行证据 | UNENFORCED |
| replace_pane.go:7 "@err a failed replacement leaves a dead pane visible instead of deleting it" | replace_pane.go:47 先设 `remain-on-exit on`，失败路径都不恢复；读代码相符，无运行证据 | UNENFORCED |
| replace_pane.go:8 "@inv no keystroke injection, no sibling pane/session changes, bounded waits" | 只用 display-message / set-option / respawn-pane 与对进程号的 SIGTERM；等待上限 8 秒（replace_pane.go:54）加每次 tmux 调用 10 秒；读代码相符，无运行证据 | UNENFORCED |

## 谱系 / Lineage

- 7732374cf（2026-10-05）"fix(session): resolve switch_mode errors, upgrade legacy workers, and eliminate TUI placeholder state (issue #54)" 引入 replace_pane.go，未同时引入测试。到 f41ed2682 为止该文件只有这一次提交。
