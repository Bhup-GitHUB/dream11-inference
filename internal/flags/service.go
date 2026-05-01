package flags

import (
	"context"
	"errors"
	"hash/fnv"
	"math"
	"sort"
	"sync"
	"time"

	"dream11-inference/internal/events"
)

type Mode string

const (
	StaticConfig Mode = "static_config"
	Experiment   Mode = "ab_experiment"
	Bandit       Mode = "bandit"
)

type Variant struct {
	Key    string  `json:"key"`
	Share  float64 `json:"share"`
	Weight float64 `json:"weight"`
}

type Flag struct {
	Key      string    `json:"key"`
	Mode     Mode      `json:"mode"`
	Status   string    `json:"status"`
	Variants []Variant `json:"variants"`
}

type EvaluationRequest struct {
	UserID  string            `json:"user_id"`
	FlagKey string            `json:"flag_key"`
	Context map[string]string `json:"context"`
}

type EvaluationResponse struct {
	FlagKey      string `json:"flag_key"`
	Variant      string `json:"variant"`
	Reason       string `json:"reason"`
	AssignmentID string `json:"assignment_id"`
}

type Service struct {
	mu    sync.RWMutex
	flags map[string]Flag
	bus   *events.Bus
}

func NewService(bus *events.Bus) *Service {
	return &Service{
		flags: make(map[string]Flag),
		bus:   bus,
	}
}

func (s *Service) Seed() {
	s.Upsert(Flag{
		Key:    "payment_route_provider",
		Mode:   Bandit,
		Status: "running",
		Variants: []Variant{
			{Key: "razorpay", Weight: 0.45},
			{Key: "cashfree", Weight: 0.35},
			{Key: "paytm", Weight: 0.20},
		},
	})
	s.Upsert(Flag{
		Key:    "contest_pricing_experiment",
		Mode:   Experiment,
		Status: "running",
		Variants: []Variant{
			{Key: "control", Share: 0.50},
			{Key: "reduced_entry_fee", Share: 0.50},
		},
	})
	s.Upsert(Flag{
		Key:    "upi_retry_enabled",
		Mode:   StaticConfig,
		Status: "running",
		Variants: []Variant{
			{Key: "enabled"},
		},
	})
}

func (s *Service) Upsert(flag Flag) {
	s.mu.Lock()
	s.flags[flag.Key] = flag
	s.mu.Unlock()
}

func (s *Service) Get(key string) (Flag, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	flag, ok := s.flags[key]
	return flag, ok
}

func (s *Service) Evaluate(ctx context.Context, req EvaluationRequest) (EvaluationResponse, error) {
	if req.UserID == "" || req.FlagKey == "" {
		return EvaluationResponse{}, errors.New("user_id and flag_key are required")
	}

	s.mu.RLock()
	flag, ok := s.flags[req.FlagKey]
	s.mu.RUnlock()
	if !ok {
		return EvaluationResponse{}, errors.New("flag not found")
	}
	if flag.Status != "running" {
		return EvaluationResponse{}, errors.New("flag is not running")
	}

	variant, reason := choose(flag, req.UserID)
	resp := EvaluationResponse{
		FlagKey:      flag.Key,
		Variant:      variant,
		Reason:       reason,
		AssignmentID: flag.Key + ":" + req.UserID + ":" + variant,
	}

	s.bus.Publish(events.Event{
		Type:   "flag_evaluated",
		UserID: req.UserID,
		Properties: map[string]any{
			"flag_key": flag.Key,
			"variant":  variant,
			"mode":     string(flag.Mode),
			"reason":   reason,
		},
	})

	return resp, nil
}

func choose(flag Flag, userID string) (string, string) {
	switch flag.Mode {
	case StaticConfig:
		return flag.Variants[0].Key, "static_config"
	case Experiment:
		return experimentVariant(flag, userID), "stable_hash"
	case Bandit:
		return banditVariant(flag, userID), "weighted_bandit"
	default:
		return flag.Variants[0].Key, "fallback"
	}
}

func experimentVariant(flag Flag, userID string) string {
	bucket := hashFloat(flag.Key + ":" + userID)
	cursor := 0.0
	for _, variant := range flag.Variants {
		cursor += variant.Share
		if bucket < cursor {
			return variant.Key
		}
	}
	return flag.Variants[len(flag.Variants)-1].Key
}

func banditVariant(flag Flag, userID string) string {
	variants := append([]Variant(nil), flag.Variants...)
	sort.SliceStable(variants, func(i, j int) bool {
		return variants[i].Key < variants[j].Key
	})

	total := 0.0
	for _, variant := range variants {
		total += math.Max(variant.Weight, 0)
	}
	if total == 0 {
		return variants[0].Key
	}

	pick := hashFloat(flag.Key+":"+userID+":"+time.Now().UTC().Format("2006-01-02T15:04")) * total
	cursor := 0.0
	for _, variant := range variants {
		cursor += math.Max(variant.Weight, 0)
		if pick <= cursor {
			return variant.Key
		}
	}
	return variants[len(variants)-1].Key
}

func hashFloat(value string) float64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return float64(h.Sum64()%10000) / 10000
}
