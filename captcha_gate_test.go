package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAcceptSignupCreatesCampaignOutputsAfterBothChecks(t *testing.T) {
	cases := []struct {
		name  string
		email string
	}{
		{name: "donor", email: "alex@example.org"},
		{name: "volunteer", email: "sam@example.org"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"ok":true,"data":{},"error":null,"metadata":{}}`))
			}))
			defer server.Close()
			client := &Client{BaseURL: server.URL, Key: "test-key", HTTP: server.Client()}
			receipt, reminder, err := AcceptSignup(context.Background(), client, Signup{Email: tc.email, Token: "captcha", IP: "192.0.2.4"})
			if err != nil {
				t.Fatal(err)
			}
			if receipt.Email != tc.email || reminder.Email != receipt.Email {
				t.Fatalf("unexpected outputs: %+v %+v", receipt, reminder)
			}
		})
	}
}
