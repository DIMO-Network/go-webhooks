package webhooks

// Service values accepted by the API.
const (
	ServiceSignals = "signals"
	ServiceEvents  = "events"
)

// Status values accepted by the API.
const (
	StatusEnabled  = "enabled"
	StatusDisabled = "disabled"
)

// RegisterWebhookRequest is the payload for creating a webhook.
type RegisterWebhookRequest struct {
	// Service is the subsystem producing the metric: "signals" or "events".
	// Cannot be updated after creation.
	Service string `json:"service"`

	// MetricName is the fully qualified event/signal to monitor,
	// e.g. "vss.speed" for signals or "behavior.harshBraking" for events.
	// Cannot be updated after creation.
	MetricName string `json:"metricName"`

	// Condition is a CEL expression evaluated against the metric.
	Condition string `json:"condition"`

	// CoolDownPeriod is the minimum seconds between successive firings.
	CoolDownPeriod int `json:"coolDownPeriod"`

	// TargetURL is the HTTPS endpoint that will receive callbacks.
	TargetURL string `json:"targetURL"`

	// VerificationToken must be echoed back by TargetURL during the
	// registration handshake.
	VerificationToken string `json:"verificationToken"`

	// DisplayName is a user-friendly unique name per developer license.
	// Defaults to the webhook ID if omitted.
	DisplayName string `json:"displayName,omitempty"`

	// Description is an optional human-friendly explanation of the webhook.
	Description string `json:"description,omitempty"`

	// Status sets the initial state (e.g. "enabled" or "disabled").
	Status string `json:"status,omitempty"`
}

// RegisterWebhookResponse is returned by RegisterWebhook.
type RegisterWebhookResponse struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// UpdateWebhookRequest is the payload for updating a webhook.
// Service and MetricName are immutable and cannot be changed here.
// Omit fields to leave them unchanged.
type UpdateWebhookRequest struct {
	Condition      string `json:"condition,omitempty"`
	CoolDownPeriod int    `json:"coolDownPeriod,omitempty"`
	// TargetURL changes the callback endpoint. Changing it requires
	// VerificationToken: the API verifies the new URL the same way as at
	// registration before saving the change.
	TargetURL   string `json:"targetURL,omitempty"`
	Status      string `json:"status,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Description string `json:"description,omitempty"`
	// VerificationToken is the token the new TargetURL must return as the
	// body of a 200 response to the verification request. Required when
	// TargetURL changes; ignored otherwise.
	VerificationToken string `json:"verificationToken,omitempty"`
}

// UpdateWebhookResponse is returned by UpdateWebhook.
type UpdateWebhookResponse struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// GenericResponse is the shape used for simple status endpoints (subscribe,
// unsubscribe, delete).
type GenericResponse struct {
	Message string `json:"message"`
}

// WebhookView is a webhook configuration as returned by the API.
type WebhookView struct {
	ID             string `json:"id"`
	Service        string `json:"service"`
	MetricName     string `json:"metricName"`
	Condition      string `json:"condition"`
	CoolDownPeriod int    `json:"coolDownPeriod"`
	TargetURL      string `json:"targetURL"`
	Status         string `json:"status"`
	DisplayName    string `json:"displayName"`
	Description    string `json:"description"`
	FailureCount   int    `json:"failureCount"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

// SubscriptionView describes a webhook subscription as returned by
// ListVehicleSubscriptions.
type SubscriptionView struct {
	WebhookID   string    `json:"webhookId"`
	AssetDID    AssetDID  `json:"assetDid"`
	Description string    `json:"description"`
	CreatedAt   string    `json:"createdAt"`
}

// AssetDID is the ERC-721 DID identifying a vehicle asset.
// The API returns a structured object; the string form used in path parameters
// (e.g. "did:erc721:...") is what you pass to subscribe/unsubscribe calls.
type AssetDID struct {
	ChainID  int64  `json:"chainId"`
	Contract []byte `json:"contract"`
	TokenID  string `json:"tokenId"`
}

// SignalDefinition describes a signal available for webhook conditions.
type SignalDefinition struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Unit        string   `json:"unit"`
	ValueType   string   `json:"valueType"`
	Permissions []string `json:"permissions"`
}
