package webhooks

import (
	"context"
	"net/url"
)

// ListWebhooks returns every webhook registered for the developer.
//
// GET /v1/webhooks
func (c *Client) ListWebhooks(ctx context.Context) ([]WebhookView, error) {
	var out []WebhookView
	if err := c.do(ctx, "GET", "/v1/webhooks", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RegisterWebhook creates a new webhook. The API validates the TargetURL by
// calling it and expecting a 200 response that echoes VerificationToken.
//
// POST /v1/webhooks
func (c *Client) RegisterWebhook(ctx context.Context, req RegisterWebhookRequest) (*RegisterWebhookResponse, error) {
	var out RegisterWebhookResponse
	if err := c.do(ctx, "POST", "/v1/webhooks", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSignals returns the list of signal names available for conditions.
//
// GET /v1/webhooks/signals
func (c *Client) ListSignals(ctx context.Context) ([]SignalDefinition, error) {
	var out []SignalDefinition
	if err := c.do(ctx, "GET", "/v1/webhooks/signals", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListVehicleSubscriptions returns every webhook subscription for the given
// vehicle.
//
// GET /v1/webhooks/vehicles/{assetDID}
func (c *Client) ListVehicleSubscriptions(ctx context.Context, assetDID string) ([]SubscriptionView, error) {
	var out []SubscriptionView
	path := "/v1/webhooks/vehicles/" + url.PathEscape(assetDID)
	if err := c.do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListWebhookVehicles returns the asset DIDs of every vehicle subscribed to
// the webhook.
//
// GET /v1/webhooks/{webhookId}
func (c *Client) ListWebhookVehicles(ctx context.Context, webhookID string) ([]string, error) {
	var out []string
	path := "/v1/webhooks/" + url.PathEscape(webhookID)
	if err := c.do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateWebhook updates a webhook by ID. Service and MetricName cannot be
// changed. The failure count is reset to 0 on update.
//
// PUT /v1/webhooks/{webhookId}
func (c *Client) UpdateWebhook(ctx context.Context, webhookID string, req UpdateWebhookRequest) (*UpdateWebhookResponse, error) {
	var out UpdateWebhookResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID)
	if err := c.do(ctx, "PUT", path, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteWebhook deletes a webhook by ID.
//
// DELETE /v1/webhooks/{webhookId}
func (c *Client) DeleteWebhook(ctx context.Context, webhookID string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID)
	if err := c.do(ctx, "DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Subscribe associates a single vehicle with a webhook.
//
// POST /v1/webhooks/{webhookId}/subscribe/{assetDID}
func (c *Client) Subscribe(ctx context.Context, webhookID, assetDID string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/subscribe/" + url.PathEscape(assetDID)
	if err := c.do(ctx, "POST", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SubscribeAll subscribes every vehicle shared with the developer to the
// webhook.
//
// POST /v1/webhooks/{webhookId}/subscribe/all
func (c *Client) SubscribeAll(ctx context.Context, webhookID string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/subscribe/all"
	if err := c.do(ctx, "POST", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SubscribeList subscribes a specific set of asset DIDs to the webhook in a
// single call.
//
// POST /v1/webhooks/{webhookId}/subscribe/list
func (c *Client) SubscribeList(ctx context.Context, webhookID string, assetDIDs []string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/subscribe/list"
	if err := c.do(ctx, "POST", path, assetDIDs, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Unsubscribe removes a vehicle's subscription from a webhook.
//
// DELETE /v1/webhooks/{webhookId}/unsubscribe/{assetDID}
func (c *Client) Unsubscribe(ctx context.Context, webhookID, assetDID string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/unsubscribe/" + url.PathEscape(assetDID)
	if err := c.do(ctx, "DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UnsubscribeAll removes every shared-vehicle subscription for the webhook.
//
// DELETE /v1/webhooks/{webhookId}/unsubscribe/all
func (c *Client) UnsubscribeAll(ctx context.Context, webhookID string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/unsubscribe/all"
	if err := c.do(ctx, "DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UnsubscribeList removes subscriptions for a specific set of asset DIDs.
//
// DELETE /v1/webhooks/{webhookId}/unsubscribe/list
func (c *Client) UnsubscribeList(ctx context.Context, webhookID string, assetDIDs []string) (*GenericResponse, error) {
	var out GenericResponse
	path := "/v1/webhooks/" + url.PathEscape(webhookID) + "/unsubscribe/list"
	if err := c.do(ctx, "DELETE", path, assetDIDs, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
