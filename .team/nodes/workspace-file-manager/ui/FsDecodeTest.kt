/*
 * Copyright 2026 AgentMirror Project Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package dev.agentmirror.app.files

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

// wfm.v1.1 §3.4 decode edge cases: BOM, window-cut multibyte, NUL sniff, CRLF, CSP placement, preview kinds.
class FsDecodeTest {
    private fun bytes(vararg b: Int) = ByteArray(b.size) { b[it].toByte() }

    @Test fun nulInFirst8KiBIsBinary() {
        assertTrue(looksBinary(ByteArray(100).also { it.fill('a'.code.toByte()); it[10] = 0 }))
        assertFalse(looksBinary(ByteArray(9000).also { it.fill('a'.code.toByte()); it[8500] = 0 }))
    }

    @Test fun bomStrippedAndCrlfNormalised() {
        val b = bytes(0xEF, 0xBB, 0xBF) + "a\r\nb".toByteArray()
        assertEquals("a\nb", decodePreview(b, truncated = false))
    }

    @Test fun windowCutMultibyteIsDroppedOnlyWhenTruncated() {
        val zhong = "中".toByteArray() // E4 B8 AD
        val cut = "ab".toByteArray() + zhong.copyOf(2)
        assertEquals("ab", decodePreview(cut, truncated = true))
        assertEquals("ab�", decodePreview(cut, truncated = false))
        val emoji = "😀".toByteArray() // 4 bytes
        assertEquals("x", decodePreview("x".toByteArray() + emoji.copyOf(3), truncated = true))
        assertEquals("x😀", decodePreview("x".toByteArray() + emoji, truncated = true))
    }

    @Test fun cspGoesAfterDoctypeOrFirst() {
        val withDoctype = withCsp("<!DOCTYPE html><html><body>x</body></html>")
        assertTrue(withDoctype.startsWith("<!DOCTYPE html><meta http-equiv=\"Content-Security-Policy\""))
        assertTrue(withCsp("<p>x</p>").startsWith("<meta http-equiv=\"Content-Security-Policy\""))
    }

    @Test fun previewKindsFollowServerHintAndSniff() {
        val md = FsEntry("README.md", "file", size = 10, preview = "markdown")
        val ready = FilesViewModel.buildPreview(md, "README.md", FsPreviewBytes("# T\n\ntext".toByteArray(), 10)) as PreviewUi.Ready
        assertEquals(PreviewKind.Markdown, ready.kind)
        assertTrue(ready.blocks.isNotEmpty())
        val bin = FilesViewModel.buildPreview(md, "README.md", FsPreviewBytes(bytes(0x41, 0x00, 0x42), 3))
        assertTrue(bin is PreviewUi.Binary)
        val big = FilesViewModel.buildPreview(FsEntry("a.txt", "file", size = 5_000_000, preview = "text"), "a.txt",
            FsPreviewBytes("line1\nline2".toByteArray(), 5_000_000)) as PreviewUi.Ready
        assertTrue(big.truncated)
        assertEquals(listOf("line1", "line2"), big.lines)
    }

    @Test fun strictEntryPolicyNeverFollowsSymlinks() {
        assertTrue(FsEntry("l", "symlink", target = "dir").blocked)
        assertTrue(FsEntry("f", "other").blocked)
        assertFalse(FsEntry("d", "dir").blocked)
    }
}
