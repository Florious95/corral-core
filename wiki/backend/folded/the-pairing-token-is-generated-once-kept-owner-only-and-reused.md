# 配对令牌只生成一次、仅属主可读并在重启后复用 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 显式令牌（参数或环境变量）优先且从不落盘，这样自动令牌文件在切回自动模式时仍然有效；代价是删除令牌文件不能吊销显式令牌。
2. 令牌一旦无法解析就让启动失败，绝不带空令牌启动：空令牌会接受空的认证帧，等同匿名旁路。
3. 令牌只出现在二维码与打印的指引里；日志只写来源（explicit 或 auto）与存放目录。

## 代码对照 / Contradictions

- 声称：server/README.md:70-72 与 docs/protocol.md:384 说自动令牌保存在「系统用户配置目录下的 `agentmirror/token`」。代码：server/cmd/agentmirrord/main.go:139 把状态目录传给令牌解析，server/cmd/agentmirrord/pidfile.go:79-84 在给出 `-state-dir` / `AGENTMIRROR_STATE_DIR` 时用该目录（@f41ed2682）。令牌实际位于「状态目录/token」，只有未覆盖状态目录时两者才相同。类别：PATH。
- 缺陷线索（静态阅读，低置信度）：令牌先写入 token.tmp 再改名，写入用的权限 0600 只在新建文件时生效（server/internal/pairing/token.go:101）；若 token.tmp 事先存在且权限更宽，改名后的令牌文件沿用该宽权限。主机身份的同类写入多了一步显式 chmod（server/internal/pairing/host_id.go:68），令牌没有。
- 已核对且相符：server/README.md:54、:72-76（吊销步骤、显式令牌不写文件且优先）、docs/protocol.md:385-386、requirement-base/entries/011-技术路线裁定.md:11（二维码载令牌）。

## 谱系 / Lineage

- 9b80d4f0f（2026-09-28）整体导入后未再改动。令牌相关的八个单元用例（包内四个、守护进程入口四个）在见证账本两次默认运行中均为绿；删除文件后重启生成新令牌这一吊销旅程没有任何驱动走过。
