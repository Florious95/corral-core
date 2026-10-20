package cursorprovider

// @contract
// @pre The native instance's continuous transport has ended, not merely a viewer subscription.
// @post Unconfirmed deliveries become unknown without replacing a settled human answer.
// @err Archive failures retain the visible transport failure; no response is retried.
// @inv Closing a phone/legacy projection does not call this instance-level operation.

// TransportLost seals active requests and unconfirmed responses. It never sends
// a second native answer or marks a write as confirmed delivery.
func (i *Interactions) TransportLost() {
	i.mu.Lock()
	defer i.mu.Unlock()
	defer func() { i.replyGuards = make(map[string]*interactionWait) }()
	ids := map[string]bool{}
	for id := range i.unconfirmed {
		ids[id] = true
	}
	for id := range i.pending {
		ids[id] = true
	}
	for id := range ids {
		wait, ok := i.pending[id]
		if !ok {
			var r interactionRecord
			if i.mapper.store.load(i.recordKey(id), &r) != nil {
				continue
			}
			wait = &interactionWait{record: r}
		}
		i.markUnknownLocked(wait)
	}
}
