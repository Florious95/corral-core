# 二进制镜像帧携带魔数、版本、种类与会话引用 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 魔数和版本放在最外层，解码方先验证这几个字节，再信任其余内容；残缺的镜像流必须报错，不能悄悄写坏客户端的终端网格。
2. 单帧 1 MiB 上限只在编码侧执行：服务端不会发出超限帧，解码侧不设上限。服务端从不解码客户端的二进制消息（客户端发来的二进制消息一律拒绝），所以解码侧不设上限不会给服务端带来内存风险。
3. 历史页回复带 12 字节元数据头，报告服务端收敛后的实际区间，客户端据此锚定滚动视口。行数为 0 的回复在两个方向上都被拒绝。

## 代码对照 / Contradictions

- 主张：docs/protocol.md:297 写「单帧 payload 上限 1 MiB」。代码：server/internal/protocol/binary.go:41@f41ed2682 定义 1 << 20，只在编码校验中检查；binary.go:155 的注释与解码实现都不设上限。分类：WEAKER（server/docs/README.md:78 写的是「编码 payload 上限 1MiB」，这一条与代码一致，记为 MET）。
- 主张：docs/protocol.md:316 只要求历史页 `req_id ≥ 1`。代码：binary.go:199 与 :224 在解码和编码两侧都拒绝 `line_count = 0`。分类：STRICTER。
- 与代码一致（MET）的主张：docs/protocol.md:283-298 的布局（魔数 "RA"、版本 1、种类、引用长度、引用、负载）与「reflen=0 非法、引用上限 255 字节」；docs/protocol.md:299-305 的三种 kind；docs/protocol.md:313 的 12 字节大端头；server/internal/protocol/doc.go:13-16 的「二进制帧头带会话引用和协议版本字节」。

## 谱系 / Lineage

- 二进制编解码在 9b80d4f0f（2026-09-28，单仓导入提交）之前就已存在；历史页元数据头随 requirement 006 的本地滚动加入。
- 见证：binary_test.go 的六个用例在两次账本运行中均为绿；同名的 TestScrollbackConvergedRange 在 api 包里是 FLAKY，但那是另一个测试文件里的另一个用例，与本文件无关。
