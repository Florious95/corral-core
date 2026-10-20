import { hex64, freezeSurface, requireSurface } from './surface-protocol.js';

export const ViewportMode = Object.freeze({ Opening: 'Opening', Follow: 'Follow', Reading: 'Reading', Suspended: 'Suspended' });
export const initialViewport = () => freezeSurface({ mode: 'Opening', anchor: null, unreadCount: 0, newestUnread: null, resumeMode: 'Follow' });
function anchor(value) {
  requireSurface(value && Number.isFinite(value.offset_dp) && Math.abs(value.offset_dp) <= 100000, 'READING_ANCHOR'); hex64(value.locator);
  return { locator: value.locator, offset_dp: value.offset_dp };
}
/** Pure effects: the UI performs at most one layout-tail or semantic-anchor correction per frame.
 * @inv Data/height changes never leave Reading; only explicit bottom or ended tail gesture can.
 */
export const ViewportReducer = Object.freeze({
  initial: initialViewport,
  reduce(state, event) {
    let next = { ...state }, scrollToTail = false, restoreAnchor = null;
    switch (event.type) {
      case 'opened':
        next.mode = event.follow ? 'Follow' : 'Reading'; next.anchor = event.follow ? null : anchor(event.anchor);
        scrollToTail = event.follow; restoreAnchor = next.anchor; break;
      case 'read':
        next.mode = 'Reading'; next.anchor = anchor(event.anchor); break;
      case 'layout':
      case 'items': {
        const reading = next.mode === 'Reading' || (next.mode === 'Suspended' && next.resumeMode === 'Reading');
        if (reading) for (const loc of event.appended || []) {
          hex64(loc);
          if (next.newestUnread === null || loc > next.newestUnread) { next.unreadCount = Math.min(2147483647, next.unreadCount + 1); next.newestUnread = loc; }
        }
        if (next.mode === 'Follow') scrollToTail = true;
        else if (next.mode === 'Reading') restoreAnchor = next.anchor;
        break;
      }
      case 'bottom':
        requireSurface(Number.isFinite(event.distanceRows) && event.distanceRows >= 0, 'TAIL_DISTANCE');
        if (event.explicit || (event.gestureEnded && event.distanceRows <= 1)) {
          next.mode = 'Follow'; next.anchor = null; next.unreadCount = 0; next.newestUnread = null; scrollToTail = true;
        }
        break;
      case 'suspend':
        if (next.mode !== 'Suspended') { next.resumeMode = next.mode === 'Reading' ? 'Reading' : 'Follow'; next.mode = 'Suspended'; }
        break;
      case 'resume':
        if (next.mode === 'Suspended') { next.mode = next.resumeMode; scrollToTail = next.mode === 'Follow'; restoreAnchor = next.mode === 'Reading' ? next.anchor : null; }
        break;
      case 'boundary':
        next.mode = event.anchor ? 'Reading' : 'Follow'; next.anchor = event.anchor ? anchor(event.anchor) : null;
        next.unreadCount = 0; next.newestUnread = null; restoreAnchor = next.anchor; scrollToTail = next.mode === 'Follow'; break;
      default: requireSurface(false, 'VIEWPORT_EVENT');
    }
    return freezeSurface({ state: next, scrollToTail, restoreAnchor });
  },
});
