package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/pkg/browser"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type AuthCmd struct {
	Login       AuthLoginCmd       `kong:"cmd,help='Login with OAuth2'"`
	Status      AuthStatusCmd      `kong:"cmd,help='Show authentication status'"`
	Credentials AuthCredentialsCmd `kong:"cmd,help='Import OAuth client credentials JSON'"`
}

type AuthLoginCmd struct {
	Port    int    `kong:"help='Port for OAuth callback server',default=8080"`
	Remote  bool   `kong:"help='Remote/headless mode (two-step: print URL then exchange)'"`
	Step    int    `kong:"help='Remote auth step: 1=print URL, 2=exchange code',default=0"`
	AuthURL string `kong:"help='Redirect URL from browser (for --remote --step 2)',name='auth-url'"`
	Manual  bool   `kong:"help='Manual mode - paste the full redirect URL after authorizing'"`
}

type AuthStatusCmd struct {
}

type AuthCredentialsCmd struct {
	File string `kong:"arg,help='Path to client_secret JSON file from Google Cloud Console'"`
}

func (cmd *AuthCredentialsCmd) Run(ctx *Context) error {
	data, err := os.ReadFile(cmd.File)
	if err != nil {
		return fmt.Errorf("failed to read %s: %v", cmd.File, err)
	}

	// Validate it's a valid credentials file
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}
	if _, ok := raw["installed"]; !ok {
		if _, ok := raw["web"]; !ok {
			// Maybe it's a flat format (like gogcli)
			var flat struct {
				ClientID     string `json:"client_id"`
				ClientSecret string `json:"client_secret"`
			}
			if err := json.Unmarshal(data, &flat); err != nil || flat.ClientID == "" {
				return fmt.Errorf("credentials file must contain 'installed' or 'web' key, or flat client_id/client_secret")
			}
			// Convert flat format to installed format
			wrapped := map[string]interface{}{
				"installed": map[string]interface{}{
					"client_id":     flat.ClientID,
					"client_secret": flat.ClientSecret,
					"redirect_uris": []string{"http://127.0.0.1"},
				},
			}
			data, _ = json.MarshalIndent(wrapped, "", "  ")
		}
	}

	credsPath, err := getCredsPath()
	if err != nil {
		return err
	}
	if err := os.WriteFile(credsPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write credentials: %v", err)
	}
	fmt.Printf("Credentials saved to %s\n", credsPath)
	return nil
}

func (cmd *AuthLoginCmd) Run(ctx *Context) error {
	account := ctx.Account
	if account == "" {
		account = "default"
	}

	config, err := getOAuthConfig()
	if err != nil {
		return err
	}

	// Update redirect URL with the configured port
	redirectURL := fmt.Sprintf("http://127.0.0.1:%d/oauth2/callback", cmd.Port)
	config.RedirectURL = redirectURL

	state := fmt.Sprintf("st%d", time.Now().UnixNano())

	var token *oauth2.Token

	if cmd.Remote {
		return cmd.runRemoteFlow(ctx, config, account, state)
	} else if cmd.Manual {
		return cmd.runManualFlow(ctx, config, account, state)
	} else {
		// Standard flow: start local callback server + open browser
		token, err = cmd.runServerFlow(config, state)
		if err != nil {
			return err
		}
	}

	return cmd.saveAndConfirm(account, token)
}

// runRemoteFlow handles --remote mode (two-step for headless environments)
func (cmd *AuthLoginCmd) runRemoteFlow(ctx *Context, config *oauth2.Config, account, state string) error {
	if cmd.Step == 2 {
		// Step 2: exchange the redirect URL for a token
		if cmd.AuthURL == "" {
			return fmt.Errorf("--auth-url is required for --remote --step 2")
		}
		// Parse code from the redirect URL
		code, err := extractCodeFromURL(cmd.AuthURL)
		if err != nil {
			return fmt.Errorf("failed to extract code from URL: %v", err)
		}
		token, err := config.Exchange(context.Background(), code)
		if err != nil {
			return fmt.Errorf("failed to exchange code: %v", err)
		}
		return cmd.saveAndConfirm(account, token)
	}

	// Step 1 (or no step specified): print the auth URL
	url := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Printf("Visit this URL to authorize:\n%s\n\n", url)
	fmt.Printf("After authorizing, copy the redirect URL from your browser and run:\n")
	fmt.Printf("  yt auth login --remote --step 2 --auth-url '<redirect-url>'\n")
	return nil
}

// runManualFlow handles --manual mode (paste redirect URL interactively)
func (cmd *AuthLoginCmd) runManualFlow(ctx *Context, config *oauth2.Config, account, state string) error {
	url := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Printf("Visit this URL to authorize:\n%s\n\n", url)
	fmt.Printf("After authorizing, you'll be redirected to a URL that won't load.\n")
	fmt.Printf("Copy the URL from your browser's address bar and paste it here.\n\n")
	fmt.Print("Paste redirect URL: ")

	var redirectURL string
	_, err := fmt.Scanln(&redirectURL)
	if err != nil {
		return fmt.Errorf("failed to read URL: %v", err)
	}

	code, err := extractCodeFromURL(redirectURL)
	if err != nil {
		return fmt.Errorf("failed to extract code: %v", err)
	}

	token, err := config.Exchange(context.Background(), code)
	if err != nil {
		return fmt.Errorf("failed to exchange code: %v", err)
	}
	return cmd.saveAndConfirm(account, token)
}

// runServerFlow handles default mode (local callback server)
func (cmd *AuthLoginCmd) runServerFlow(config *oauth2.Config, state string) (*oauth2.Token, error) {
	callbackCh, serverErr := startOAuthCallbackServer(cmd.Port)
	if serverErr != nil {
		return nil, fmt.Errorf("failed to start OAuth callback server: %v", serverErr)
	}

	url := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	err := browser.OpenURL(url)
	if err != nil {
		fmt.Printf("Failed to open browser.\nVisit this URL to authorize:\n%s\n", url)
	} else {
		fmt.Println("Browser opened for authorization. Waiting for callback...")
	}

	callback := <-callbackCh
	if callback.State != state {
		return nil, fmt.Errorf("state mismatch: expected %s, got %s", state, callback.State)
	}

	return config.Exchange(context.Background(), callback.Code)
}

func (cmd *AuthLoginCmd) saveAndConfirm(account string, token *oauth2.Token) error {
	if err := saveToken(account, token); err != nil {
		return fmt.Errorf("failed to save token: %v", err)
	}
	fmt.Printf("Successfully authenticated account '%s'\n", account)
	return nil
}

func extractCodeFromURL(rawURL string) (string, error) {
	if len(rawURL) == 0 {
		return "", fmt.Errorf("empty URL")
	}
	for _, part := range splitQuery(rawURL) {
		if len(part) > 5 && part[:5] == "code=" {
			return decodeURLValue(part[5:]), nil
		}
	}
	return "", fmt.Errorf("no 'code' parameter found in URL: %s", rawURL)
}

func splitQuery(rawURL string) []string {
	// Find the query string
	qIdx := -1
	for i, c := range rawURL {
		if c == '?' {
			qIdx = i
			break
		}
	}
	if qIdx < 0 {
		return nil
	}
	query := rawURL[qIdx+1:]
	// Split by &
	var parts []string
	start := 0
	for i, c := range query {
		if c == '&' {
			parts = append(parts, query[start:i])
			start = i + 1
		}
	}
	parts = append(parts, query[start:])
	return parts
}

func decodeURLValue(s string) string {
	// Simple URL decode for %XX sequences
	var result []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			hi := unhex(s[i+1])
			lo := unhex(s[i+2])
			if hi >= 0 && lo >= 0 {
				result = append(result, byte(hi<<4|lo))
				i += 2
				continue
			}
		} else if s[i] == '+' {
			result = append(result, ' ')
			continue
		}
		result = append(result, s[i])
	}
	return string(result)
}

func unhex(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'f':
		return int(c - 'a' + 10)
	case 'A' <= c && c <= 'F':
		return int(c - 'A' + 10)
	}
	return -1
}

func (cmd *AuthStatusCmd) Run(ctx *Context) error {
	account := ctx.Account
	if account == "" {
		account = "default"
	}

	token, err := loadToken(account)
	if err != nil {
		fmt.Printf("Account '%s': Not authenticated\n", account)
		return nil
	}

	config, err := getOAuthConfig()
	if err != nil {
		return fmt.Errorf("failed to get OAuth config: %v", err)
	}

	client := config.Client(context.Background(), token)
	service, err := youtube.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		fmt.Printf("Account '%s': Token exists but failed to create service: %v\n", account, err)
		return nil
	}

	call := service.Channels.List([]string{"id", "snippet"}).Mine(true)
	resp, err := call.Do()
	if err != nil {
		fmt.Printf("Account '%s': Token exists but API call failed: %v\n", account, err)
		return nil
	}

	if len(resp.Items) == 0 {
		fmt.Printf("Account '%s': Authenticated but no channel found\n", account)
	} else {
		channel := resp.Items[0]
		fmt.Printf("Account '%s': Authenticated\n", account)
		fmt.Printf("  Channel: %s\n", channel.Snippet.Title)
		fmt.Printf("  Channel ID: %s\n", channel.Id)
		if token.Expiry.IsZero() {
			fmt.Printf("  Token: Valid (no expiry)\n")
		} else if time.Now().Before(token.Expiry) {
			fmt.Printf("  Token: Valid (expires %v)\n", token.Expiry)
		} else {
			fmt.Printf("  Token: Expired (will auto-refresh)\n")
		}
	}

	return nil
}

type CallbackResult struct {
	Code  string
	State string
}

func startOAuthCallbackServer(port int) (<-chan CallbackResult, error) {
	callbackCh := make(chan CallbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state")

		if code != "" && state != "" {
			callbackCh <- CallbackResult{Code: code, State: state}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, "<h1>✅ Authorization successful!</h1><p>You can close this window.</p>")
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, "<h1>❌ Authorization failed</h1><p>Missing code or state parameter.</p>")
		}
	})

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}

	server := &http.Server{
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		defer close(callbackCh)
		defer listener.Close()
		time.AfterFunc(5*time.Minute, func() { server.Close() })
		server.Serve(listener)
	}()

	return callbackCh, nil
}
