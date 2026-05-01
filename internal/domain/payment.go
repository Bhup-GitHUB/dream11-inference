package domain

import (
	"context"
	"errors"

	"dream11-inference/internal/events"
	"dream11-inference/internal/flags"
)

type PaymentService struct {
	flags *flags.Service
	bus   *events.Bus
}

type DepositRequest struct {
	UserID  string  `json:"user_id"`
	Amount  float64 `json:"amount"`
	Region  string  `json:"region"`
	Device  string  `json:"device"`
	ForceOK bool    `json:"force_ok"`
}

type DepositResponse struct {
	UserID   string  `json:"user_id"`
	Amount   float64 `json:"amount"`
	Provider string  `json:"provider"`
	Status   string  `json:"status"`
}

func NewPaymentService(flags *flags.Service, bus *events.Bus) *PaymentService {
	return &PaymentService{flags: flags, bus: bus}
}

func (s *PaymentService) Deposit(ctx context.Context, req DepositRequest) (DepositResponse, error) {
	if req.UserID == "" || req.Amount <= 0 {
		return DepositResponse{}, errors.New("user_id and positive amount are required")
	}

	decision, err := s.flags.Evaluate(ctx, flags.EvaluationRequest{
		UserID:  req.UserID,
		FlagKey: "payment_route_provider",
		Context: map[string]string{
			"region": req.Region,
			"device": req.Device,
		},
	})
	if err != nil {
		return DepositResponse{}, err
	}

	status := "failed"
	if req.ForceOK || paymentWouldPass(req.UserID, decision.Variant) {
		status = "succeeded"
	}

	s.bus.Publish(events.Event{
		Type:   "deposit_attempted",
		UserID: req.UserID,
		Properties: map[string]any{
			"amount":   req.Amount,
			"provider": decision.Variant,
			"region":   req.Region,
			"device":   req.Device,
		},
	})

	eventType := "deposit_failed"
	if status == "succeeded" {
		eventType = "deposit_succeeded"
	}

	s.bus.Publish(events.Event{
		Type:   eventType,
		UserID: req.UserID,
		Properties: map[string]any{
			"amount":   req.Amount,
			"provider": decision.Variant,
			"region":   req.Region,
			"device":   req.Device,
		},
	})

	return DepositResponse{
		UserID:   req.UserID,
		Amount:   req.Amount,
		Provider: decision.Variant,
		Status:   status,
	}, nil
}

func paymentWouldPass(userID, provider string) bool {
	score := 0
	for _, r := range userID + provider {
		score += int(r)
	}
	return score%5 != 0
}
