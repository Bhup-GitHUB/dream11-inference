package warehouse

import (
	"sync"

	"dream11-inference/internal/events"
)

type UserFeature struct {
	UserID          string  `json:"user_id"`
	DepositAttempts int     `json:"deposit_attempts"`
	DepositFailures int     `json:"deposit_failures"`
	WalletSpend     float64 `json:"wallet_spend"`
	ContestJoins    int     `json:"contest_joins"`
	Region          string  `json:"region"`
	Device          string  `json:"device"`
	Treated         bool    `json:"treated"`
	Propensity      float64 `json:"propensity"`
}

type Store struct {
	mu     sync.RWMutex
	events []events.Event
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Append(event events.Event) {
	s.mu.Lock()
	s.events = append(s.events, event)
	s.mu.Unlock()
}

func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events)
}

func (s *Store) Events() []events.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]events.Event(nil), s.events...)
}

func (s *Store) Features() []UserFeature {
	return BuildFeatures(s.Events())
}

func BuildFeatures(input []events.Event) []UserFeature {
	byUser := make(map[string]*UserFeature)

	for _, event := range input {
		if event.UserID == "" {
			continue
		}

		feature := byUser[event.UserID]
		if feature == nil {
			feature = &UserFeature{UserID: event.UserID}
			byUser[event.UserID] = feature
		}

		if region, ok := event.Properties["region"].(string); ok && region != "" {
			feature.Region = region
		}
		if device, ok := event.Properties["device"].(string); ok && device != "" {
			feature.Device = device
		}

		switch event.Type {
		case "deposit_attempted":
			feature.DepositAttempts++
		case "deposit_failed":
			feature.DepositFailures++
			feature.Treated = true
		case "wallet_spent":
			feature.WalletSpend += number(event.Properties["amount"])
		case "contest_joined":
			feature.ContestJoins++
		}
	}

	out := make([]UserFeature, 0, len(byUser))
	for _, feature := range byUser {
		feature.Propensity = propensity(*feature)
		out = append(out, *feature)
	}
	return out
}

func propensity(feature UserFeature) float64 {
	score := 0.12
	score += float64(feature.DepositAttempts) * 0.12
	score += float64(feature.ContestJoins) * 0.06
	if feature.Region == "rajasthan" {
		score += 0.18
	}
	if feature.Device == "android" {
		score += 0.08
	}
	if score > 0.95 {
		return 0.95
	}
	return score
}

func number(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0
	}
}
