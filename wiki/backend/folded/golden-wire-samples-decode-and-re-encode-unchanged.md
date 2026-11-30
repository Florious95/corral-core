# 金样本解码后重编码保持不变 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 金样本是 Go 端与客户端共用的线上字节夹具，用来拦截协议漂移。JSON 样本做语义比较（解析后比较值），因为样本文件带缩进；二进制样本做逐字节比较。
2. 会话结构增加四轴字段后，`listing.json` 与 `list_delta.json` 仍要能按旧形状解码，但当前编码器会多写这些字段，于是测试对这两份样本只检查解码，不检查重编码。这样保住了旧样本的解码兼容性，代价是失去了它们的线上形状锁定。
3. 后来新增的帧类型（创建 agent、关闭会话、通知、二级列表、浮层、预贴图片、滚轮、在场状态、面板模式、会话对话）都没有补金样本，只有各自的往返单测。

## 代码对照 / Contradictions

- 主张：docs/protocol.md:410 与 server/internal/protocol/golden_test.go:16-17、:83 写每个样本「字节级稳定（decode→re-encode 不变）」。代码：golden_test.go:102@f41ed2682 对 JSON 样本用语义相等比较，且跳过 `listing.json` 与 `list_delta.json` 的重编码比较。只有三个二进制样本是逐字节比较（golden_test.go:126）。分类：WEAKER。
- 主张：docs/protocol.md:406 写「每种控制帧类型一个 golden 样本」，:411 写「新增帧类型必须同步补样本」。代码：testdata 下有 15 个 JSON 样本，覆盖 14 种帧类型（`input` 有两个变体）；server/internal/protocol/frametype.go 与 conversation.go 共声明 38 种帧类型。分类：NUMBER（「必须补样本」没有任何机制强制，属于 UNENFORCED）。
- 二进制样本解码断言不比较起始行与行数（golden_test.go:119），但随后的逐字节重编码比较会发现这两个字段的任何偏差，所以没有漏检。

## 谱系 / Lineage

- 金样本与 golden_test.go 在 9b80d4f0f（2026-09-28，单仓导入提交）之前就已存在；跳过 listing/list_delta 重编码的分支随四轴会话字段加入。
- 见证：TestJSONGoldenFixtures 与 TestBinaryGoldenFixtures 在两次账本运行中均为绿。
