package causal

import (
	"testing"

	"dream11-inference/internal/warehouse"
)

func TestEstimateShowsNegativeDepositFailureImpact(t *testing.T) {
	features := []warehouse.UserFeature{
		{UserID: "t1", DepositAttempts: 1, DepositFailures: 1, WalletSpend: 10, ContestJoins: 1, Region: "mumbai", Device: "android", Treated: true, Propensity: 0.5},
		{UserID: "t2", DepositAttempts: 1, DepositFailures: 1, WalletSpend: 12, ContestJoins: 1, Region: "mumbai", Device: "android", Treated: true, Propensity: 0.52},
		{UserID: "c1", DepositAttempts: 1, WalletSpend: 40, ContestJoins: 1, Region: "mumbai", Device: "android", Propensity: 0.51},
		{UserID: "c2", DepositAttempts: 1, WalletSpend: 44, ContestJoins: 1, Region: "mumbai", Device: "android", Propensity: 0.53},
	}

	report, err := Estimate(features)
	if err != nil {
		t.Fatal(err)
	}
	if report.EstimatedImpact >= 0 {
		t.Fatalf("expected negative impact, got %.2f", report.EstimatedImpact)
	}
	if report.MatchedControlUsers != 2 {
		t.Fatalf("expected 2 matched controls, got %d", report.MatchedControlUsers)
	}
}
