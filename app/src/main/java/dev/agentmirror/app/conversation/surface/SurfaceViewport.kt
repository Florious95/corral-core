package dev.agentmirror.app.conversation.surface

import kotlin.math.min

enum class ViewportMode { Opening, Follow, Reading, Suspended }
data class ReadingAnchor(val key: ItemKey, val offsetDp: Float) {
    init { require(offsetDp.isFinite() && kotlin.math.abs(offsetDp) <= 100_000f) }
}
data class SurfaceViewport(
    val mode: ViewportMode = ViewportMode.Opening,
    val anchor: ReadingAnchor? = null,
    val unreadCount: Int = 0,
    val newestUnread: Hex64? = null,
    val resumeMode: ViewportMode = ViewportMode.Follow,
)
sealed interface ViewportEvent {
    data class Opened(val follow: Boolean, val anchor: ReadingAnchor?) : ViewportEvent
    data class Read(val anchor: ReadingAnchor) : ViewportEvent
    data class Layout(val appended: List<Hex64> = emptyList()) : ViewportEvent
    data class Bottom(val explicit: Boolean, val gestureEnded: Boolean, val distanceRows: Float) : ViewportEvent
    data object Suspend : ViewportEvent
    data object Resume : ViewportEvent
    data class Boundary(val anchor: ReadingAnchor?) : ViewportEvent
}
data class ViewportEffect(val state: SurfaceViewport, val scrollToTail: Boolean = false, val restoreAnchor: ReadingAnchor? = null)

/** Pure layout policy. Components never scroll for every token or replace while Reading.
 * @contract Renderer executes one coalesced effect after layout using stable ItemKey and dp offset.
 * @inv Selecting/history gestures leave Follow; data updates cannot restore Follow by themselves.
 */
object ViewportReducer {
    fun reduce(state: SurfaceViewport, event: ViewportEvent): ViewportEffect = when (event) {
        is ViewportEvent.Opened -> {
            require(event.follow || event.anchor != null)
            val next = state.copy(mode = if (event.follow) ViewportMode.Follow else ViewportMode.Reading, anchor = if (event.follow) null else event.anchor)
            ViewportEffect(next, event.follow, next.anchor)
        }
        is ViewportEvent.Read -> ViewportEffect(state.copy(mode = ViewportMode.Reading, anchor = event.anchor))
        is ViewportEvent.Layout -> {
            var next = state
            val reading = state.mode == ViewportMode.Reading || (state.mode == ViewportMode.Suspended && state.resumeMode == ViewportMode.Reading)
            if (reading) event.appended.forEach { loc ->
                if (next.newestUnread == null || loc > next.newestUnread!!) next = next.copy(unreadCount = min(Int.MAX_VALUE.toLong(), next.unreadCount.toLong() + 1).toInt(), newestUnread = loc)
            }
            ViewportEffect(next, next.mode == ViewportMode.Follow, if (next.mode == ViewportMode.Reading) next.anchor else null)
        }
        is ViewportEvent.Bottom -> {
            require(event.distanceRows.isFinite() && event.distanceRows >= 0)
            if (event.explicit || (event.gestureEnded && event.distanceRows <= 1f)) ViewportEffect(state.copy(mode = ViewportMode.Follow, anchor = null, unreadCount = 0, newestUnread = null), scrollToTail = true)
            else ViewportEffect(state)
        }
        ViewportEvent.Suspend -> if (state.mode == ViewportMode.Suspended) ViewportEffect(state) else ViewportEffect(state.copy(mode = ViewportMode.Suspended, resumeMode = if (state.mode == ViewportMode.Reading) ViewportMode.Reading else ViewportMode.Follow))
        ViewportEvent.Resume -> if (state.mode != ViewportMode.Suspended) ViewportEffect(state) else ViewportEffect(state.copy(mode = state.resumeMode), scrollToTail = state.resumeMode == ViewportMode.Follow, restoreAnchor = if (state.resumeMode == ViewportMode.Reading) state.anchor else null)
        is ViewportEvent.Boundary -> ViewportEffect(state.copy(mode = if (event.anchor == null) ViewportMode.Follow else ViewportMode.Reading, anchor = event.anchor, unreadCount = 0, newestUnread = null), scrollToTail = event.anchor == null, restoreAnchor = event.anchor)
    }
}
