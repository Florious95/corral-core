package cursorprovider

// @contract
// @pre Turn cancellation is a proven native prompt result, not a user stop gesture alone.
// @post Only associated pending interactions are sealed; background turns remain independent.
// @err Persistence/publication errors remain visible to the Provider, never implicit approval.
// @inv Awaiting-input and awaiting-approval describe separate human-interaction kinds.

// Awaiting returns live human-request counts, not unconfirmed native deliveries.
func (i *Interactions) Awaiting() (approval, input bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, wait := range i.pending {
		if !wait.record.Settled {
			approval = approval || wait.record.Approval != nil
			input = input || wait.record.Questionnaire != nil
		}
	}
	return
}

// CancelTurn resolves related waits only after a correlated native cancellation.
func (i *Interactions) CancelTurn(turnID string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	for id, wait := range i.pending {
		if wait.record.TurnID != turnID || wait.record.Settled {
			continue
		}
		if err := i.settleLocked(wait, "cancel", nil, "turn_cancel", cancelledResponse()); err != nil {
			return err
		}
		r := wait.record
		r.Delivery = "confirmed"
		if r.Questionnaire != nil {
			b := *r.Questionnaire
			r.Questionnaire = &b
			b.NativeDelivery = "confirmed"
		} else {
			b := *r.Approval
			r.Approval = &b
			b.State = "cancelled"
		}
		if err := i.mapper.revise(&r.Card); err != nil {
			return err
		}
		r.Card = materialize(r)
		if err := i.save(r); err != nil {
			return err
		}
		wait.record = r
		delete(i.unconfirmed, id)
		if err := i.publish(r.Card); err != nil {
			return err
		}
	}
	return nil
}
