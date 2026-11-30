# 创建 agent 在锚点旁打开锁定名字的窗口，否则返回受控原因 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 语义错误一律走带类型的 `create_agent_result`，不用错误帧：协议层只检查 `req_id`，空字段留给结果路径，客户端总能按 `req_id` 收到一个原因闭集中的答复。原因字符串从不携带命令输出或环境信息。
2. 锚点必须同时满足三条：引用能在目录中找到、目录条目的引用与请求完全一致、条目的工作目录等于请求的 `workspace`。工作区与锚点不符时回 `target_not_found`，而不是在别的目录里开窗口。
3. 新窗口建好之后立即关闭自动重命名、禁止程序改名，并把面板标题设成 agent 名，这样不支持命名参数的 CLI 也无法覆盖用户起的名字。
4. tmux 一旦接受新建窗口，新面板就归用户所有，之后改窗口选项失败时不做清理。结果是：这时客户端会收到 `launch_failed`，而主机上已经多出一个窗口。代码有意接受这一点，以免误杀用户的面板。

## 代码对照 / Contradictions

- 线索（阅读得出，未运行）：server/internal/bridge/create_window.go:16-17@f41ed2682 声明新建窗口后不做清理；create_window.go:41-49 在关闭自动重命名、禁止改名或设置标题失败时返回错误；server/internal/api/create_agent.go:140-143 把任何错误都映射为 `launch_failed`。所以 `launch_failed` 不保证主机上没有新窗口。没有测试覆盖这一路径。置信度：低（需要 tmux 在 new-window 成功后又拒绝 set-option，实际很少发生）。
- 共享路径：同一个创建函数也服务 conversation_create 的结构化启动（多出等待私有 socket 就绪与失败时关闭面板的步骤），那部分属于结构化会话契约，不在本契约内。

## 谱系 / Lineage

- 创建 agent 随 5530953e3（2026-10-01）恢复，f828236f2（2026-10-04）加入结构化分支，7732374cf（2026-10-05）修订。TestCreateAgentUsesAnchorSessionAndLocksTmuxName（真实 tmux）、TestCreateAgentFrameReturnsTypedResult、TestValidateAgentName、TestCreateAgentFramesRoundTrip 与 TestCreateAgentResultRejectsUncontrolledReason 在两次账本运行中均为绿。
