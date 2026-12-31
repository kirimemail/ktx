package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func TestDomainsCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "no subcommand",
			args:    []string{},
			wantErr: true,
			errMsg:  "domains command requires subcommand",
		},
		{
			name:    "unknown subcommand",
			args:    []string{"unknown"},
			wantErr: true,
			errMsg:  "unknown domains subcommand",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := DomainsCmd(client, "example.com", tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("DomainsCmd() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errMsg != "" {
				if tt.wantErr && err.Error() != tt.errMsg && !contains(err.Error(), tt.errMsg) {
					t.Errorf("DomainsCmd() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestCredentialsCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "no subcommand",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "unknown subcommand",
			args:    []string{"unknown"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CredentialsCmd(client, "example.com", tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("CredentialsCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSendCmd_Validation(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		domain  string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "missing required flags",
			args:    []string{},
			domain:  "",
			wantErr: true,
			errMsg:  "usage: ktx send",
		},
		{
			name:    "missing domain",
			args:    []string{"-from", "a@b.com", "-to", "c@d.com", "-subject", "test"},
			domain:  "",
			wantErr: true,
			errMsg:  "domain is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SendCmd(client, tt.domain, tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendCmd() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errMsg != "" {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("SendCmd() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestValidateCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "no subcommand",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "unknown subcommand",
			args:    []string{"unknown"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCmd(client, tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSuppressionsCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "no subcommand",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "unknown subcommand",
			args:    []string{"unknown"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SuppressionsCmd(client, "example.com", tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("SuppressionsCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestWebhooksCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "no subcommand",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "unknown subcommand",
			args:    []string{"unknown"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WebhooksCmd(client, "example.com", tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("WebhooksCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLogsCmd_MissingDomain(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	err := LogsCmd(client, "", []string{})
	if err == nil {
		t.Error("LogsCmd() expected error for missing domain")
	}
	if !contains(err.Error(), "domain is required") {
		t.Errorf("LogsCmd() error = %v, want error containing 'domain is required'", err)
	}
}

func TestAPIKeysCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "no subcommand", args: []string{}, wantErr: true},
		{name: "unknown subcommand", args: []string{"unknown"}, wantErr: true},
		{name: "get missing domain", args: []string{"get"}, wantErr: true},
		{name: "create missing domain", args: []string{"create"}, wantErr: true},
		{name: "update-scopes missing domain", args: []string{"update-scopes"}, wantErr: true},
		{name: "revoke missing domain", args: []string{"revoke"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := APIKeysCmd(client, "", tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("APIKeysCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAPITokensCmd_Subcommands(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "no subcommand", args: []string{}, wantErr: true},
		{name: "unknown subcommand", args: []string{"unknown"}, wantErr: true},
		{name: "create missing name", args: []string{"create"}, wantErr: true},
		{name: "update-scopes missing id", args: []string{"update-scopes"}, wantErr: true},
		{name: "update-scopes invalid id", args: []string{"update-scopes", "abc"}, wantErr: true},
		{name: "regenerate missing id", args: []string{"regenerate"}, wantErr: true},
		{name: "revoke missing id", args: []string{"revoke"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := APITokensCmd(client, tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("APITokensCmd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDomainsCmd_NewSubcommandsRequireDomain(t *testing.T) {
	client := smtpsdk.NewClient("testuser", "testtoken")
	for _, sub := range []string{"ed25519-status", "generate-ed25519", "regenerate-dkim", "regenerate-verification-code"} {
		t.Run(sub, func(t *testing.T) {
			if err := DomainsCmd(client, "example.com", []string{sub}); err == nil {
				t.Errorf("DomainsCmd(%s) expected error for missing domain", sub)
			}
		})
	}
}

func TestSplitList(t *testing.T) {
	if got := splitList(""); got == nil || len(got) != 0 {
		t.Fatalf("splitList(\"\") = %#v, want non-nil empty slice", got)
	}
	if got := splitList("a, b"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("splitList(\"a, b\") = %#v", got)
	}
}

func TestAPITokensCreate_Flags(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/user/api-tokens" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("invalid request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"token":"secret","data":{"id":1,"name":"ci"}}`))
	}))
	defer srv.Close()

	client := smtpsdk.NewClient("testuser", "testtoken", smtpsdk.WithBaseURL(srv.URL))
	err := APITokensCmd(client, []string{"create", "ci", "-scopes", "logs:read", "-domains", "example.com", "-expires-at", "2027-01-01T00:00:00Z"})
	if err != nil {
		t.Fatalf("APITokensCmd() error = %v", err)
	}
	if body["name"] != "ci" {
		t.Errorf("name = %v, want ci", body["name"])
	}
	if body["expires_at"] != "2027-01-01T00:00:00Z" {
		t.Errorf("expires_at = %v", body["expires_at"])
	}
	if scopes, ok := body["scopes"].([]any); !ok || len(scopes) != 1 || scopes[0] != "logs:read" {
		t.Errorf("scopes = %v", body["scopes"])
	}
	if domains, ok := body["domains"].([]any); !ok || len(domains) != 1 || domains[0] != "example.com" {
		t.Errorf("domains = %v", body["domains"])
	}
}

func TestAPIKeysCreate_Scopes(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/domains/example.com/api-key" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("invalid request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"api_key":"key","api_secret":"secret","api_scopes":["logs:read"]}`))
	}))
	defer srv.Close()

	client := smtpsdk.NewClient("testuser", "testtoken", smtpsdk.WithBaseURL(srv.URL))
	err := APIKeysCmd(client, "", []string{"create", "example.com", "logs:read,messages:write"})
	if err != nil {
		t.Fatalf("APIKeysCmd() error = %v", err)
	}
	scopes, ok := body["scopes"].([]any)
	if !ok || len(scopes) != 2 || scopes[0] != "logs:read" || scopes[1] != "messages:write" {
		t.Errorf("scopes = %v", body["scopes"])
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
