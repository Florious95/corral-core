package cursorprovider

// @contract
// @pre Caller holds the mapper lock and supplies an instance-local content slot.
// @post Replacement tool content retains stable card identity without appending old arrays.
// @err Archive/identity persistence failures abort projection publication.
// @inv Fallback remains read-only and subject to disclosure policy.

import (
	"errors"
	"os"
)

func (m *Mapper) stableFallback(key, providerType string, raw []byte, reason string) (Card, error) {
	var previous Card
	loadErr := m.store.load(key, &previous)
	if loadErr != nil && !errors.Is(loadErr, os.ErrNotExist) {
		return Card{}, loadErr
	}
	card, err := m.fallback(providerType, raw, reason)
	if err != nil {
		return Card{}, err
	}
	if loadErr == nil {
		card.CardID = previous.CardID
		card.Locator = previous.Locator
		if err := m.revise(&card); err != nil {
			return Card{}, err
		}
	}
	if err := m.store.save(key, card); err != nil {
		return Card{}, err
	}
	return card, nil
}
