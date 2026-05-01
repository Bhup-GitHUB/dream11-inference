package flags

import (
	"context"
	"testing"

	"dream11-inference/internal/events"
)

func TestExperimentAssignmentIsStable(t *testing.T) {
	service := NewService(events.NewBus())
	service.Upsert(Flag{
		Key:    "pricing",
		Mode:   Experiment,
		Status: "running",
		Variants: []Variant{
			{Key: "control", Share: 0.5},
			{Key: "variant", Share: 0.5},
		},
	})

	first, err := service.Evaluate(context.Background(), EvaluationRequest{UserID: "u1", FlagKey: "pricing"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Evaluate(context.Background(), EvaluationRequest{UserID: "u1", FlagKey: "pricing"})
	if err != nil {
		t.Fatal(err)
	}

	if first.Variant != second.Variant {
		t.Fatalf("expected stable assignment, got %s then %s", first.Variant, second.Variant)
	}
}
