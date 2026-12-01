# 预贴图片在发送前把图片路径贴进面板 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 选图上传成功时就把路径贴进面板，而不是等到点发送：CLI 识别路径并在后台解码图片，用户继续输入说明文字的这段时间正好盖过解码时间，发送时通常不必再等。
2. 只记每个会话最近一次预贴（引用、路径、时间），发送时路径必须逐字节一致才算命中；换了图就走完整的粘贴加等待流程，不复用旧时间戳。命中一次就删除记录。
3. 服务端从不清理面板里已经贴上但未发送的路径：占位符在镜像里对用户可见，不是静默残留；靠读 CLI 界面来判断能否清理，会引入一个容易悄悄失效的依赖。
4. 预贴成功不回任何帧，结果由镜像流里出现的路径体现；失败才回错误帧。

## 代码对照 / Contradictions

- 父级 L1 措辞：agents-are-created-and-closed-from-the-phone 的第三条写「每个会话短时间保留最近一次附带图片的预览，供客户端显示」。代码：服务端保留的是「最近一次预贴的路径与时间」，用途是让随后的发送少等或免于重贴（server/internal/api/attach_preview.go:39-78@f41ed2682），没有任何供客户端读取或显示预览的接口，记录也没有过期时间，只在命中时删除或被下一次预贴覆盖。
- 名不副实：TestInputWithMatchingPreviewSkipsRepaste（server/internal/api/attach_preview_api_test.go:73-106）的名字说「跳过重贴」，但它自己的注释承认在 `cat` 面板上无法区分是否重贴，只断言回执成功且说明文字出现在镜像里。「不重贴」的机制级证明在 bridge 层的 TestInjectAfterPreviewNeverPastes，不在本契约的见证范围内。
- 名不副实：TestAttachPreviewPastesIntoMirrorWithNoAck 的名字说「没有回执」，但它用的等待函数（server/internal/api/tmux_test.go:145-147）在等镜像时跳过所有控制帧，所以并不检查服务器是否回了帧。「成功不回帧」只有代码阅读支持（server/internal/api/ws_handler.go 中预贴处理在成功时直接返回）。
- 镜像预言：TestRemainingSettleDelay 用生产常量计算期望值，所以它只证明「剩余等待 = 2 秒减已过时间，下限为 0」这一形状，不证明常量本身等于 2 秒。在本次有界阅读中，没有找到按字面值固定 2 秒的测试：bridge 层的等待测试（server/internal/bridge/inject_attachment_test.go:356、:383）同样用这个常量计算界限。2 秒取自 server/internal/bridge/bridge.go:319@f41ed2682。

## 谱系 / Lineage

- 两步预贴来自 requirement 057；记录与扣减逻辑在 9b80d4f0f（2026-09-28，单仓导入提交）之前就已存在。attach_preview_test.go 的五个用例、attach_preview_api_test.go 的八个用例（真实 tmux 的 `cat` 面板）在两次账本运行中均为绿。
