# 落盘的上传获得全新的安全文件名并返回绝对路径 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 客户端文件名只取基名，并把字母数字与 `.`、`-`、`_` 以外的每个字符换成 `_`，路径无法借文件名逃出上传目录。
2. 时间戳前缀加独占创建保证不覆盖；同一秒内撞名时只重试一次，换一个更长的前缀。
3. 文件名截断到 255 字节时保留短扩展名与唯一性前缀，只裁主干，避免长名 `….jpg` 丢掉后缀或触发系统的名称过长错误。
4. 错误答复只含固定的代码与原因，不含目录位置与令牌；日志里只记 errno 类别。

## 代码对照 / Contradictions

- 不可达分支（运行时已复现）：清洗（server/internal/api/upload.go:413-429）在截断（server/internal/api/upload.go:322）之前执行，每个非 ASCII 字符都已变成一个 `_`，所以截断时的 UTF-8 字符边界回退（server/internal/api/upload.go:397-408）在 HTTP 路径上永远拿不到多字节输入，只能被直接调用截断函数的单元测试触达。探针：上传名为 200 个「测」加 `.jpg` 的文件，落盘名为前缀加 200 个 `_` 加 `.jpg`，共 227 字节，根本没有截断。TestUploadLongUTF8FileNameKeepsJpg 与 TestUploadDaemonLongJpgE2E 的 utf8 子例只检查长度与后缀，在这一路径上必然成立，名字暗示的「保留中文」并不存在。
- 观察（静态阅读）：重试前缀的时间格式串（server/internal/api/upload.go:327）在三位零之前没有小数点，Go 把这三个零当作字面量，所以重试前缀是「秒级时间戳 + 字面 000 + 纳秒数」，不是毫秒。
- 已核对且相符：docs/protocol.md:362-364（200 返回 `{"path": 绝对路径}`、清洗基名、UTC 前缀）、server/README.md:55（默认目录）、requirement-base/entries/011-技术路线裁定.md:13（multipart 上传、主机落盘、路径注入）。

## 谱系 / Lineage

- 9b80d4f0f（2026-09-28）整体导入，5530953e3（2026-10-01）恢复全量服务端能力。upload_fs_test.go 的十三个用例在见证账本两次默认运行中均为绿。
