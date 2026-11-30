# 主机提供四个命令固定的 agent 启动器 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 启动器集合写死在服务端，客户端只能从中选一个，不能让守护进程执行任意可执行文件。
2. 命令保留裸名（`pi`、`codex`、`agent`、`grok`），不在启动时解析成绝对路径：tmux 在新窗口里按用户的 PATH 查找，用户自己的包装脚本可以正常生效。代价是守护进程不再确认这些命令真的存在；命令不存在时，失败发生在新窗口里，而不是在创建请求阶段。
3. 四个启动器都使用 tmux 命名（窗口名即 agent 名），不猜测各个 CLI 的命名参数；跳过审批的参数只有在启动器声明支持时才会追加。

## 代码对照 / Contradictions

- 主张：server/internal/protocol/frames.go:63-64 写「clients may only offer providers and flags that this daemon verified at startup」；server/internal/api/server.go:151-153 写启动器集合「computed once so a client cannot request arbitrary executables or unverified flags」。代码：server/internal/api/create_agent.go:48-51@f41ed2682 明确不在启动时解析或验证命令，启动器列表是固定常量。「不能请求任意可执行文件」成立（MET），「启动时验证过」不成立。分类：UNENFORCED。
- 休眠分支：create_agent.go:87 的 CLI 命名分支要求启动器的命名方式为 `cli` 并带命名参数函数，而出厂的四个启动器都是 `tmux` 且没有命名参数函数，所以这一分支在生产路径上无法到达。协议仍允许 `naming: "cli"`（auth_ack 与 create_agent_result 的校验都接受它）。
- 重复候选：TestPiAgentLauncherUsesTmuxNamingWithoutGuessedFlags 与 TestAgentLauncherTmuxFallbackOmitsCliNameFlag 自建启动器后检查命令拼装，TestAgentLaunchersKeepBareCommandsAndCapabilities 对出厂的四个启动器检查同一拼装规则（加跳过参数时）。前两者只多出一个断言：不加跳过参数时 `pi` 的命令也是单独的 `pi`。

## 谱系 / Lineage

- 启动器集合随 5530953e3（2026-10-01）「restore full server capabilities」恢复；四个用例在两次账本运行中均为绿。
