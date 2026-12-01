# 每个原生工具调用是一张状态只来自证据的工具卡片 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 原生工具虽有 34 个分支，但都发同一种 ACP 工具调用形状，所以只用一个通用转换器，按工具名称做标题，不为每个工具写专用解析。
2. "completed" 不等于成功：只有输出里有明确的成功证据（退出码 0、成功标记）才显示成功，否则是未知；明确的失败证据（非零退出码、错误、拒绝）优先于完成标记。
3. 补丁语义：更新里缺省或为 null 的字段保留旧值，内容数组整体替换而不是追加；卡片身份持久化，映射器重启后仍是同一张卡。
4. 原生的 oldText/newText 片段没有完整性证明，只作为只读的降级卡片保留，不生成带行号的差异卡片。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:79 "先持久化可披露事件、来源、关联与业务结果，再分配 Corral seq/locator/revision" | 新卡片先从计数器取得 locator 与 revision（计数器本身已落盘，server/internal/cursorprovider/mapper.go:46-52@f41ed2682），卡片记录随后才保存，发布在保存之后（adapter.go:379-382@f41ed2682） | ORDER |
| server/internal/cursorprovider/README.md:55-58 "ACP tool call/update shapes share one generic converter for the versioned 34 native branches……completed without result proof is unknown" | mapper.go:116-302、314-346@f41ed2682 | MET |
| 34 个分支的清单 | 见证用例从 server/docs/blueprints/evidence/cursor/native-output-inventory.json 读取（inventory_test.go），这是一份文档证据文件；映射器从不按工具名分支 | 见证依赖文档文件 |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入工具卡片映射。
