package api

import (
	"bytes"
	"testing"
)

// TestXOAUTH2AuthStart confirms xoauth2Auth.Start returns the exact
// unencoded SASL XOAUTH2 initial-response bytes per the mechanism's spec
// - net/smtp's Client.Auth does the base64 encoding itself (same as the
// stdlib's own PlainAuth), so this type must not encode it a second time.
func TestXOAUTH2AuthStart(t *testing.T) {
	auth := &xoauth2Auth{username: "user@example.com", accessToken: "ya29.fake-test-token"}

	mech, resp, err := auth.Start(nil)
	if err != nil {
		t.Fatalf("Start returned an error: %v", err)
	}
	if mech != "XOAUTH2" {
		t.Fatalf("expected mechanism %q, got %q", "XOAUTH2", mech)
	}

	want := []byte("user=user@example.com\x01auth=Bearer ya29.fake-test-token\x01\x01")
	if !bytes.Equal(resp, want) {
		t.Fatalf("unexpected Start response:\n got:  %q\n want: %q", resp, want)
	}
}

// TestXOAUTH2AuthNext confirms Next sends an empty continuation (not an
// error) when the server hands back a more=true challenge - e.g. the
// base64 JSON error blob Microsoft sends on a failed XOAUTH2 attempt -
// letting the resulting SMTP error surface normally through Client.Auth
// instead of Next itself failing the handshake a second way.
func TestXOAUTH2AuthNext(t *testing.T) {
	auth := &xoauth2Auth{username: "user@example.com", accessToken: "ya29.fake-test-token"}

	resp, err := auth.Next([]byte(`{"status":"401","schemes":"bearer mspoauth","scope":"https://outlook.office.com/SMTP.Send"}`), true)
	if err != nil {
		t.Fatalf("Next returned an error: %v", err)
	}
	if resp != nil {
		t.Fatalf("expected an empty continuation, got %q", resp)
	}
}
