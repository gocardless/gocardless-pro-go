package gocardless

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestWebhookFailsWithInvalidSignature(t *testing.T) {
	wh, err := NewWebhookHandler("testing", EventHandlerFunc(func(e Event) error {
		t.Error("unexpected call")
		return nil
	}))

	if err != nil {
		t.Fatal(err)
	}

	f, err := os.Open("testdata/webhook_request.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/webhook", f)

	wh.ServeHTTP(w, r)
	if w.Code != 498 {
		t.Fatalf("Expected %d, got %d", 498, w.Code)
	}
}

func TestParseWebhookFailsWithMissingOrNonASCIISignature(t *testing.T) {
	body := []byte(`{"events":[]}`)

	for _, sig := range []string{"", "caf\u00e9"} {
		if _, err := ParseWebhook(body, "testing", sig); err == nil {
			t.Fatalf("Expected an error for signature %q, got nil", sig)
		}
	}
}

func TestParseWebhookFailsWithEmptySecret(t *testing.T) {
	body := []byte(`{"events":[]}`)

	// A signature anyone can forge, as it is computed with an empty key.
	mac := hmac.New(sha256.New, []byte(""))
	mac.Write(body)
	forged := hex.EncodeToString(mac.Sum(nil))

	if _, err := ParseWebhook(body, "", forged); err == nil {
		t.Fatal("Expected an error for an empty secret, got nil")
	}
}

func TestWebhookSucceedsWithValidSignature(t *testing.T) {
	var called int

	wh, err := NewWebhookHandler("testing", EventHandlerFunc(func(e Event) error {
		called++
		expectedID := "EVTESTNE86TNZS"
		if e.Id != expectedID {
			t.Fatalf("Expected %q, got %q", expectedID, e.Id)
		}
		return nil
	}))

	if err != nil {
		t.Fatal(err)
	}

	f, err := os.Open("testdata/webhook_request.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/webhook", f)
	r.Header.Set("Webhook-Signature", "243f3efa57743c24eec7c5e10edc475b547830d256d5b583745afe319dd90936")

	wh.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("Expected %d, got %d", http.StatusNoContent, w.Code)
	}

	if called != 1 {
		t.Fatalf("Expected 1 call, got %d", called)
	}
}

func TestWebhookWhenHandlerFails(t *testing.T) {
	var called int

	wh, err := NewWebhookHandler("testing", EventHandlerFunc(func(e Event) error {
		called++
		expectedID := "EVTESTNE86TNZS"
		if e.Id != expectedID {
			t.Fatalf("Expected %q, got %q", expectedID, e.Id)
		}
		return errors.New("failed")
	}))

	if err != nil {
		t.Fatal(err)
	}

	f, err := os.Open("testdata/webhook_request.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/webhook", f)
	r.Header.Set("Webhook-Signature", "243f3efa57743c24eec7c5e10edc475b547830d256d5b583745afe319dd90936")

	wh.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Expected %d, got %d", http.StatusInternalServerError, w.Code)
	}

	if called != 1 {
		t.Fatalf("Expected 1 call, got %d", called)
	}
}
