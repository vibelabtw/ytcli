package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/pkg/browser"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type AuthCmd struct {
	Login  AuthLoginCmd  `kong:"cmd,help='Login with OAuth2'"`
	Status AuthStatusCmd `kong:"cmd,help='Show authentication status'"`
}

type AuthLoginCmd struct {
	Port   int  `kong:"help='Port for OAuth callback server',default=8080"`
	Remote bool `kong:"help='Remote/headless mode - display URL instead of opening browser'"`
	Manual bool `kong:"help='Manual mode - enter authorization code directly'"`
}

type AuthStatusCmd struct {
}

func (cmd *AuthLoginCmd) Run(ctx *Context) error {
	account := ctx.Account
	if account == "" {
		account = "default"
	}

	config, err := getOAuthConfig()
	if err != nil {
		return fmt.Errorf("failed to get OAuth config: %v", err)
	}

	// Generate state parameter for security
	state := fmt.Sprintf("st%d", time.Now().UnixNano())

	var token *oauth2.Token

	if cmd.Manual {
		// Manual mode: display URL and ask for code
		url := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
		fmt.Printf("Visit this URL to authorize the application:\\n%s\\n\\n", url)
		fmt.Print("Enter authorization code: ")
		
		var code string
		_, err = fmt.Scanln(&code)
		if err != nil {
			return fmt.Errorf("failed to read authorization code: %v", err)
		}

		token, err = config.Exchange(context.Background(), code)
		if err != nil {
			return fmt.Errorf("failed to exchange code for token: %v", err)
		}
	} else {
		// Server mode: start callback server
		callbackCh, serverErr := startOAuthCallbackServer(cmd.Port)
		if serverErr != nil {
			return fmt.Errorf("failed to start OAuth callback server: %v", serverErr)
		}

		url := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
		
		if cmd.Remote {
			fmt.Printf("Visit this URL to authorize the application:\\n%s\\n", url)
			fmt.Println("Waiting for authorization...")
		} else {
			err = browser.OpenURL(url)
			if err != nil {
				fmt.Printf("Failed to open browser: %v\\n", err)
				fmt.Printf("Visit this URL to authorize the application:\\n%s\\n", url)
			} else {
				fmt.Println("Browser opened for authorization. Waiting for callback...")
			}
		}

		// Wait for callback
		callback := <-callbackCh
		if callback.State != state {
			return fmt.Errorf("state mismatch: expected %s, got %s", state, callback.State)
		}

		token, err = config.Exchange(context.Background(), callback.Code)
		if err != nil {
			return fmt.Errorf("failed to exchange code for token: %v", err)
		}
	}

	// Save token
	err = saveToken(account, token)
	if err != nil {
		return fmt.Errorf("failed to save token: %v", err)
	}

	fmt.Printf("Successfully authenticated and saved token for account '%s'\\n", account)
	return nil
}

func (cmd *AuthStatusCmd) Run(ctx *Context) error {
	account := ctx.Account
	if account == "" {
		account = "default"
	}

	token, err := loadToken(account)
	if err != nil {
		fmt.Printf("Account '%s': Not authenticated\\n", account)
		return nil
	}

	// Check if token is valid by making a test API call
	config, err := getOAuthConfig()
	if err != nil {
		return fmt.Errorf("failed to get OAuth config: %v", err)
	}

	client := config.Client(context.Background(), token)
	service, err := youtube.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		fmt.Printf("Account '%s': Token exists but failed to create service: %v\\n", account, err)
		return nil
	}

	// Test with a simple API call
	call := service.Channels.List([]string{"id", "snippet"}).Mine(true)
	resp, err := call.Do()
	if err != nil {
		fmt.Printf("Account '%s': Token exists but API call failed: %v\\n", account, err)
		return nil
	}

	if len(resp.Items) == 0 {
		fmt.Printf("Account '%s': Authenticated but no channel found\\n", account)
	} else {
		channel := resp.Items[0]
		fmt.Printf("Account '%s': Authenticated\\n", account)
		fmt.Printf("  Channel: %s\\n", channel.Snippet.Title)
		fmt.Printf("  Channel ID: %s\\n", channel.Id)
		if token.Expiry.IsZero() {
			fmt.Printf("  Token: Valid (no expiry)\\n")
		} else {
			if time.Now().Before(token.Expiry) {
				fmt.Printf("  Token: Valid (expires %v)\\n", token.Expiry)
			} else {
				fmt.Printf("  Token: Expired (expired %v)\\n", token.Expiry)
			}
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
	mux.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state")
		
		if code != "" && state != "" {
			callbackCh <- CallbackResult{Code: code, State: state}
			fmt.Fprintf(w, "Authorization successful! You can close this window.")
		} else {
			fmt.Fprintf(w, "Authorization failed - missing code or state parameter")
		}
	})

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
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
		
		// Shutdown server after 2 minutes timeout
		time.AfterFunc(2*time.Minute, func() {
			server.Close()
		})
		
		server.Serve(listener)
	}()

	return callbackCh, nil
}