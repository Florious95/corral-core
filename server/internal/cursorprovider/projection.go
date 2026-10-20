package cursorprovider

// @contract
// @pre The host has authorized this session and derived capability flags from its connection.
// @post Projection retains identity and stays independent from native interaction decisions.
// @err Unbound/foreign-session content is not serialized as an authorized fallback.
// @inv A legacy observer never answers/cancels a capable peer's questionnaire.

// ProjectForCapabilities is a host-only per-reader projection, never an RPC action.
func (a *Adapter) ProjectForCapabilities(card Card, thinking, questionnaire bool) (Card, error) {
	a.mu.Lock()
	mapper := a.mapper
	a.mu.Unlock()
	if mapper == nil {
		return Card{}, ErrConflict
	}
	return mapper.ProjectForCapabilities(card, thinking, questionnaire)
}
