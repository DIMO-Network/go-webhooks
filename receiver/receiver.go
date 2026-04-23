// Package receiver provides helpers for implementing the target URL of a
// DIMO Vehicle Triggers webhook.
//
// The API validates your target URL at registration time by calling it and
// expecting a 200 response whose body echoes the verification token. After
// registration, it POSTs CloudEvents-formatted payloads to the same URL when
// the configured condition fires.
//
// The [Handler] type satisfies http.Handler and handles both the verification
// handshake and callback dispatch.
package receiver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// EventHandler is invoked for each callback the webhook receives.
// Returning a non-nil error causes the handler to respond with 500.
type EventHandler func(http.ResponseWriter, *http.Request, *Event) error

// Handler is an http.Handler that responds to the verification handshake and
// routes callback events to OnEvent.
//
// The verification handshake is any GET request, or any request with an empty
// body — the handler replies 200 with VerificationToken as the body. All other
// requests are decoded as an Event and passed to OnEvent; if OnEvent is nil,
// the handler simply replies 200.
type Handler struct {
	// VerificationToken is the plain-text token the API expects echoed back
	// during registration. Must match the token sent in RegisterWebhookRequest.
	VerificationToken string

	// OnEvent is called for each webhook callback. Optional.
	OnEvent EventHandler
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet || r.ContentLength == 0 {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, h.VerificationToken)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// An empty body after a POST is also treated as verification — some
	// implementations perform the handshake with POST and no payload.
	if len(body) == 0 {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, h.VerificationToken)
		return
	}

	evt, err := ParseEvent(body)
	if err != nil {
		http.Error(w, "parse event: "+err.Error(), http.StatusBadRequest)
		return
	}

	if h.OnEvent != nil {
		if err := h.OnEvent(w, r, evt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

// Event is the CloudEvents-formatted payload delivered to a webhook target.
// Fields follow the CloudEvents 1.0 spec plus DIMO-specific extensions.
// Data holds the raw JSON of the "data" field for flexible decoding via
// UnmarshalData.
type Event struct {
	SpecVersion     string          `json:"specversion"`
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Subject         string          `json:"subject,omitempty"`
	Time            string          `json:"time,omitempty"`
	DataContentType string          `json:"datacontenttype,omitempty"`
	DataSchema      string          `json:"dataschema,omitempty"`

	// DIMO extensions.
	Producer string `json:"producer,omitempty"`
	AssetDID string `json:"assetdid,omitempty"`

	// Data is the raw JSON payload. Use UnmarshalData to decode it into a
	// concrete type, or use the SignalData / EventData convenience methods.
	Data json.RawMessage `json:"data,omitempty"`
}

// UnmarshalData decodes the Data field into v.
func (e *Event) UnmarshalData(v any) error {
	if len(e.Data) == 0 {
		return errors.New("event: empty data")
	}
	return json.Unmarshal(e.Data, v)
}

// SignalData is the typical Data shape for webhooks configured with
// service="signals".
type SignalData struct {
	Name        string  `json:"name"`
	Timestamp   string  `json:"timestamp"`
	ValueNumber float64 `json:"valueNumber,omitempty"`
	ValueString string  `json:"valueString,omitempty"`
	Source      string  `json:"source,omitempty"`
	Producer    string  `json:"producer,omitempty"`
}

// AsSignal decodes Data as a SignalData.
func (e *Event) AsSignal() (*SignalData, error) {
	var s SignalData
	if err := e.UnmarshalData(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

// ParseEvent decodes a CloudEvents JSON payload into an Event.
func ParseEvent(b []byte) (*Event, error) {
	var e Event
	if err := json.Unmarshal(b, &e); err != nil {
		return nil, err
	}
	return &e, nil
}
