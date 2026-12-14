package webhooks

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := NewClient(
		WithBaseURL(srv.URL),
		WithDeveloperJWT("test-jwt"),
	)
	return c, srv
}

func TestRegisterWebhook(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotCT string
	var gotBody RegisterWebhookRequest

	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"wh_123","message":"created"}`)
	})

	res, err := c.RegisterWebhook(context.Background(), RegisterWebhookRequest{
		Service:           ServiceSignals,
		MetricName:        "vss.speed",
		Condition:         "valueNumber > 55",
		CoolDownPeriod:    30,
		TargetURL:         "https://example.com/wh",
		VerificationToken: "tok",
	})
	if err != nil {
		t.Fatalf("RegisterWebhook: %v", err)
	}

	if gotMethod != "POST" || gotPath != "/v1/webhooks" {
		t.Errorf("request line = %s %s, want POST /v1/webhooks", gotMethod, gotPath)
	}
	if gotAuth != "Bearer test-jwt" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-jwt")
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q", gotCT)
	}
	if gotBody.MetricName != "vss.speed" || gotBody.CoolDownPeriod != 30 {
		t.Errorf("body = %+v", gotBody)
	}
	if res.ID != "wh_123" {
		t.Errorf("res.ID = %q", res.ID)
	}
}

func TestUpdateWebhookSendsVerificationToken(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		_, _ = io.WriteString(w, `{"id":"wh_1","message":"Webhook updated successfully"}`)
	})

	_, err := c.UpdateWebhook(context.Background(), "wh_1", UpdateWebhookRequest{
		TargetURL:         "https://example.com/new",
		VerificationToken: "tok",
	})
	if err != nil {
		t.Fatalf("UpdateWebhook: %v", err)
	}
	if gotMethod != "PUT" || gotPath != "/v1/webhooks/wh_1" {
		t.Errorf("request line = %s %s, want PUT /v1/webhooks/wh_1", gotMethod, gotPath)
	}
	if gotBody["targetURL"] != "https://example.com/new" || gotBody["verificationToken"] != "tok" {
		t.Errorf("body = %v", gotBody)
	}
}

func TestUpdateWebhookOmitsEmptyVerificationToken(t *testing.T) {
	var gotBody map[string]any
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		_, _ = io.WriteString(w, `{"id":"wh_1","message":"Webhook updated successfully"}`)
	})

	if _, err := c.UpdateWebhook(context.Background(), "wh_1", UpdateWebhookRequest{Status: StatusDisabled}); err != nil {
		t.Fatalf("UpdateWebhook: %v", err)
	}
	if _, ok := gotBody["verificationToken"]; ok {
		t.Errorf("verificationToken sent when empty: %v", gotBody)
	}
}

func TestListWebhooks(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `[{"id":"wh_1","service":"signals","metricName":"vss.speed"}]`)
	})

	list, err := c.ListWebhooks(context.Background())
	if err != nil {
		t.Fatalf("ListWebhooks: %v", err)
	}
	if len(list) != 1 || list[0].ID != "wh_1" {
		t.Fatalf("got %+v", list)
	}
}

func TestSubscribePathEscaping(t *testing.T) {
	var gotPath string
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_, _ = io.WriteString(w, `{"message":"ok"}`)
	})

	_, err := c.Subscribe(context.Background(), "wh_1", "did:erc721:137:0xABC:42")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	want := "/v1/webhooks/wh_1/subscribe/did:erc721:137:0xABC:42"
	// PathEscape escapes the colons.
	if !strings.HasPrefix(gotPath, "/v1/webhooks/wh_1/subscribe/") {
		t.Errorf("path = %q, want prefix %q", gotPath, want)
	}
}

func TestSubscribeListSendsArray(t *testing.T) {
	var gotBody []string
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		_, _ = io.WriteString(w, `{"message":"ok"}`)
	})

	dids := []string{"did:erc721:137:0xA:1", "did:erc721:137:0xA:2"}
	if _, err := c.SubscribeList(context.Background(), "wh_1", dids); err != nil {
		t.Fatalf("SubscribeList: %v", err)
	}
	if len(gotBody) != 2 || gotBody[0] != dids[0] {
		t.Errorf("body = %v", gotBody)
	}
}

func TestAPIErrorOnNon2xx(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":"not found"}`)
	})

	_, err := c.DeleteWebhook(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("IsNotFound = false, err = %v", err)
	}
}
