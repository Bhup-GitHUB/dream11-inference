package app

import (
	"context"
	"fmt"

	"dream11-inference/internal/domain"
)

func SeedDemo(payments *domain.PaymentService, games *domain.GameService) {
	ctx := context.Background()

	for i := 1; i <= 80; i++ {
		userID := fmt.Sprintf("user-%03d", i)
		amount := 100 + float64(i%6)*50
		region := "mumbai"
		if i%3 == 0 {
			region = "rajasthan"
		}

		_, _ = payments.Deposit(ctx, domain.DepositRequest{
			UserID:  userID,
			Amount:  amount,
			Region:  region,
			Device:  "android",
			ForceOK: i%4 != 0,
		})

		spend := 20 + float64(i%5)*15
		if i%4 == 0 {
			spend = 5
		}

		_, _ = games.JoinContest(ctx, domain.JoinContestRequest{
			UserID:    userID,
			ContestID: fmt.Sprintf("contest-%d", i%8),
			Spend:     spend,
			Region:    region,
			Device:    "android",
		})
	}
}
