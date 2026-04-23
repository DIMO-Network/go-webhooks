// Subscribe every shared vehicle to a webhook.
//
//	DEVELOPER_JWT=ey... WEBHOOK_ID=... go run ./examples/subscribe-all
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
	id := os.Getenv("WEBHOOK_ID")
	if jwt == "" || id == "" {
		log.Fatal("DEVELOPER_JWT and WEBHOOK_ID are required")
	}

	c := webhooks.NewClient(webhooks.WithDeveloperJWT(jwt))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := c.SubscribeAll(ctx, id)
	if err != nil {
		log.Fatalf("subscribe-all: %v", err)
	}
	fmt.Println(res.Message)
}
