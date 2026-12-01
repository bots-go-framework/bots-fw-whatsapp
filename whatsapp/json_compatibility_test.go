package whatsapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebhookPreservesLegacyMemberMatching(t *testing.T) {
	body := strings.Replace(metaInboundTextWebhook, `"entry":`, `"ENTRY": [], "entry":`, 1)
	var received []InboundMessage
	handler := newTestWebhookHandler(newMemStore(), func(_ context.Context, messages []InboundMessage) error {
		received = messages
		return nil
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, postSigned(body))
	if response.Code != http.StatusOK || len(received) != 1 {
		t.Fatalf("response = %d, messages = %+v; want legacy case-insensitive last-member decoding", response.Code, received)
	}
}

func TestWebhookRejectsTrailingDocument(t *testing.T) {
	called := false
	handler := newTestWebhookHandler(newMemStore(), func(context.Context, []InboundMessage) error {
		called = true
		return nil
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, postSigned(metaInboundTextWebhook+" {}"))
	if response.Code != http.StatusBadRequest || called {
		t.Fatalf("response = %d, handler called = %v; want 400 without processing", response.Code, called)
	}
}
