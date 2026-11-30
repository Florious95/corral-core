# 差异卡片只来自经过验证的完整补丁 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只有调用方证明补丁完整且来源可信时才走结构化解析：坐标和行数逐个核对统一差异的头部，不猜行号，不读主机文件，不应用补丁。
2. 预览有上限（64 个文件、每文件 20 个块、每块 200 行、每行 2048 字符），超出时标记截断并附完整补丁资源，而不是假装完整。
3. 路径必须是安全的相对路径：拒绝绝对路径、反斜杠、盘符、控制字符和 `.`、`..` 段。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:249 "可证完整前/后文件……时才用标准库生成 FileDiffCard hunks" | 代码只解析调用方给出的统一差异补丁（server/internal/cursorprovider/diff.go:55-83@f41ed2682），没有从前后文件生成差异的路径；并且在 f41ed2682 上没有任何生产调用方，唯一调用者是测试（surface_test.go） | STALE-BEHAVIOR |
| server/internal/cursorprovider/README.md:66-70 "MapTrustedPatch requires an already audited complete unified patch……Real full-file provenance remains the blueprint's M2 probe/authorized-snapshot responsibility" | 与代码一致；"已审计"由调用方负责，包内不校验来源 | MET |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入补丁解析。
