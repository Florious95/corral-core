package dev.agentmirror.app.conversation.surface

import org.junit.Assert.*
import org.junit.Test

class DeveloperSurfaceStoreTest {
    private val session = SurfaceId("11111111-1111-4111-8111-111111111111")
    private val stream = SurfaceId("22222222-2222-4222-8222-222222222222")
    private val key = StreamKey(SessionKey("AAAQEAYEAUDAOCAJBIFQYDIOB4", session), stream)
    private fun hex(n: Int) = Hex64(n.toString(16).padStart(16, '0'))
    private fun row(locator: Int, revision: Int, text: String = "fixture") = SurfaceItem(hex(locator), hex(revision), "assistant", "2026-01-01T00:00:00.000Z", SurfaceContent.Text(text), 256)
    private fun page(items: List<SurfaceItem> = emptyList()) = SurfaceWindow(session, stream, Hex64.ZERO, "snapshot", items, items.firstOrNull()?.locator, items.lastOrNull()?.locator, false, false, null, true, items.lastOrNull()?.locator)
    private fun event(seq: Int, kind: WindowEventKind, locator: Int, revision: Int, text: String = "fixture") = SurfaceEvent(session, stream, hex(seq), kind, hex(locator), hex(revision), if (kind == WindowEventKind.delete) null else row(locator, revision, text))

    @Test fun checkpointAndTombstoneRespectLiveRevision() {
        val durable = mutableListOf<SurfaceSnapshot>()
        val store = SurfaceStore(key, { durable += it })
        store.applyWindow(page(listOf(row(1, 1))))
        assertEquals(hex(0), store.applyEvent(event(2, WindowEventKind.delete, 1, 3)).ackSeq)
        assertEquals(hex(2), store.applyEvent(event(1, WindowEventKind.replace, 1, 2)).ackSeq)
        assertTrue(store.snapshot.items.isEmpty())
        store.applyWindow(page(listOf(row(1, 1))))
        assertTrue(store.snapshot.items.isEmpty()); assertEquals(hex(2), durable.last().cursor)
        store.applyEvent(event(3, WindowEventKind.append, 2, 1))
        assertThrows(SurfaceProtocolException::class.java) { store.applyEvent(event(4, WindowEventKind.replace, 2, 1, "different")) }
        assertEquals(hex(3), store.snapshot.cursor)
    }
    @Test fun failedStorageDoesNotAdvanceCursorAndCacheIsBounded() {
        var fail = false
        val store = SurfaceStore(key, { if (fail) error("fixture disk full") }, maxItems = 3)
        store.applyWindow(page()); fail = true
        assertThrows(IllegalStateException::class.java) { store.applyEvent(event(1, WindowEventKind.append, 1, 1)) }
        assertEquals(hex(0), store.snapshot.cursor); fail = false
        store.anchor = hex(2)
        for (i in 1..100) store.applyEvent(event(i, WindowEventKind.append, i, 1))
        assertEquals(3, store.snapshot.items.size); assertTrue(store.snapshot.items.any { it.locator == hex(2) })
    }
    @Test fun viewportDoesNotFollowFromDataOrOngoingTailGesture() {
        var state = ViewportReducer.reduce(SurfaceViewport(), ViewportEvent.Opened(true, null)).state
        val anchor = ReadingAnchor(ItemKey(key, hex(2)), 12f)
        state = ViewportReducer.reduce(state, ViewportEvent.Read(anchor)).state
        val update = ViewportReducer.reduce(state, ViewportEvent.Layout(listOf(hex(3), hex(4))))
        assertFalse(update.scrollToTail); assertEquals(anchor, update.restoreAnchor)
        state = ViewportReducer.reduce(update.state, ViewportEvent.Layout(listOf(hex(4)))).state
        assertEquals(2, state.unreadCount)
        state = ViewportReducer.reduce(state, ViewportEvent.Bottom(false, false, 0f)).state
        assertEquals(ViewportMode.Reading, state.mode)
        state = ViewportReducer.reduce(state, ViewportEvent.Suspend).state
        state = ViewportReducer.reduce(state, ViewportEvent.Resume).state
        assertEquals(ViewportMode.Reading, state.mode)
        assertEquals(ViewportMode.Follow, ViewportReducer.reduce(state, ViewportEvent.Bottom(true, true, 0f)).state.mode)
    }
}
