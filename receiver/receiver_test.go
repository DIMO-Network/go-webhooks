package receiver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerificationHandshakeGET(t *testing.T) {
	h := &Handler{VerificationToken: "secret"}
	req := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Fatalf("status = %d", rr.Code)
	}
	if body := rr.Body.String(); body != "secret" {
		t.Errorf("body = %q", body)
	}
}

func TestVerificationHandshakeEmptyPOST(t *testing.T) {
	h := &Handler{VerificationToken: "secret"}
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != 200 || rr.Body.String() != "secret" {
		t.Fatalf("got %d %q", rr.Code, rr.Body.String())
	}
}

func TestOnEventCalled(t *testing.T) {
	payload := `{
      "specversion":"1.0",
      "id":"evt-1",
      "source":"dimo.signals",
      "type":"vss.speed.exceeded",
      "subject":"did:erc721:137:0xA:42",
      "data":{"name":"vss.speed","valueNumber":72.5,"timestamp":"2026-04-23T12:00:00Z"}
    }`

	var gotID string
	var gotSpeed float64
	h := &Handler{
		VerificationToken: "secret",
		OnEvent: func(w http.ResponseWriter, r *http.Request, e *Event) error {
			gotID = e.ID
			sig, err := e.AsSignal()
			if err != nil {
				return err
			}
			gotSpeed = sig.ValueNumber
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(payload))
	req.ContentLength = int64(len(payload))
	req.Header.Set("Content-Type", "application/cloudevents+json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
	if gotID != "evt-1" {
		t.Errorf("id = %q", gotID)
	}
	if gotSpeed != 72.5 {
		t.Errorf("speed = %v", gotSpeed)
	}
}

func TestMalformedPayload(t *testing.T) {
	h := &Handler{VerificationToken: "secret"}
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader("not json"))
	req.ContentLength = 8
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		body, _ := io.ReadAll(rr.Body)
		t.Fatalf("status = %d body=%s", rr.Code, body)
	}
}
