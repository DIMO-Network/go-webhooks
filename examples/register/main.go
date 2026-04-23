// Register a new webhook and print its ID.
//
//	DEVELOPER_JWT=ey... go run ./examples/register
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	webhooks "github.com/DIMO-Network/go-webhooks"
)

func main() {
	jwt := os.Getenv("DEVELOPER_JWT")
	if jwt == "" {
		log.Fatal("DEVELOPER_JWT is required")
	}

	c := webhooks.NewClient(webhooks.WithDeveloperJWT(jwt))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := c.RegisterWebhook(ctx, webhooks.RegisterWebhookRequest{
		Service:           webhooks.ServiceSignals,
		MetricName:        "vss.speed",
		Condition:         "valueNumber > 55",
		CoolDownPeriod:    30,
		TargetURL:         "https://example.com/webhook",
		VerificationToken: "my-verification-token",
		DisplayName:       "Speed alert",
		Description:       "Fires when speed exceeds 55 mph.",
		Status:            webhooks.StatusEnabled,
	})
	if err != nil {
		log.Fatalf("register: %v", err)
	}

	fmt.Printf("created webhook %s: %s\n", res.ID, res.Message)
}
