// Package webhooks is a Go client for the DIMO Vehicle Triggers API.
//
// It provides typed access to every endpoint of the webhooks service hosted at
// https://vehicle-triggers-api.dimo.zone, plus helpers in the receiver
// subpackage for implementing the target URL that receives callbacks.
//
// Basic usage:
//
//	c := webhooks.NewClient(webhooks.WithDeveloperJWT(jwt))
//	res, err := c.RegisterWebhook(ctx, webhooks.RegisterWebhookRequest{
//	        Service:           "signals",
//	        MetricName:        "vss.speed",
//	        Condition:         "valueNumber > 55",
//	        CoolDownPeriod:    30,
//	        TargetURL:         "https://example.com/webhook",
//	        VerificationToken: "secret-token",
//	})
package webhooks
