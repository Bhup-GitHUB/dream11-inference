package domain

import (
	"context"
	"errors"

	"dream11-inference/internal/events"
	"dream11-inference/internal/flags"
)

type GameService struct {
	flags *flags.Service
	bus   *events.Bus
}

type JoinContestRequest struct {
	UserID    string  `json:"user_id"`
	ContestID string  `json:"contest_id"`
	Spend     float64 `json:"spend"`
	Region    string  `json:"region"`
	Device    string  `json:"device"`
}

type JoinContestResponse struct {
	UserID    string  `json:"user_id"`
	ContestID string  `json:"contest_id"`
	Variant   string  `json:"variant"`
	Spend     float64 `json:"spend"`
	Status    string  `json:"status"`
}

func NewGameService(flags *flags.Service, bus *events.Bus) *GameService {
	return &GameService{flags: flags, bus: bus}
}

func (s *GameService) JoinContest(ctx context.Context, req JoinContestRequest) (JoinContestResponse, error) {
	if req.UserID == "" || req.ContestID == "" || req.Spend < 0 {
		return JoinContestResponse{}, errors.New("user_id, contest_id and non-negative spend are required")
	}

	decision, err := s.flags.Evaluate(ctx, flags.EvaluationRequest{
		UserID:  req.UserID,
		FlagKey: "contest_pricing_experiment",
		Context: map[string]string{
			"region": req.Region,
			"device": req.Device,
		},
	})
	if err != nil {
		return JoinContestResponse{}, err
	}

	s.bus.Publish(events.Event{
		Type:   "contest_joined",
		UserID: req.UserID,
		Properties: map[string]any{
			"contest_id": req.ContestID,
			"spend":      req.Spend,
			"variant":    decision.Variant,
			"region":     req.Region,
			"device":     req.Device,
		},
	})

	s.bus.Publish(events.Event{
		Type:   "wallet_spent",
		UserID: req.UserID,
		Properties: map[string]any{
			"amount": req.Spend,
			"region": req.Region,
			"device": req.Device,
		},
	})

	return JoinContestResponse{
		UserID:    req.UserID,
		ContestID: req.ContestID,
		Variant:   decision.Variant,
		Spend:     req.Spend,
		Status:    "joined",
	}, nil
}
