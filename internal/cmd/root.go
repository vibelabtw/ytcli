package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alecthomas/kong"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type Context struct {
	Debug   bool
	Account string
}

type CLI struct {
	Debug   bool   `kong:"help='Enable debug mode'"`
	Account string `kong:"help='Account name to use (for multi-account)'"`

	Auth      AuthCmd      `kong:"cmd,help='Authentication commands'"`
	Channel   ChannelCmd   `kong:"cmd,help='Channel management commands'"`
	Video     VideoCmd     `kong:"cmd,help='Video management commands'"`
	Playlist  PlaylistCmd  `kong:"cmd,help='Playlist management commands'"`
	Analytics AnalyticsCmd `kong:"cmd,help='Analytics commands'"`
	Caption   CaptionCmd   `kong:"cmd,help='Caption management commands'"`
	Comment   CommentCmd   `kong:"cmd,help='Comment management commands'"`

	Version VersionFlag `kong:"name='version',help='Show version information'"`
}

type VersionFlag string

func (v VersionFlag) Decode(ctx *kong.DecodeContext) error { return nil }
func (v VersionFlag) IsBool() bool                         { return true }
func (v VersionFlag) BeforeApply(app *kong.Kong, vars kong.Vars) error {
	fmt.Println(string(v))
	app.Exit(0)
	return nil
}

type OutputFormat struct {
	JSON  bool `kong:"help='Output in JSON format'"`
	Plain bool `kong:"help='Output in plain text format'"`
}

func (o OutputFormat) FormatOutput(data interface{}) error {
	if o.JSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}
	// Default table format will be handled by individual commands
	return nil
}

// Configuration and token management
func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(homeDir, ".config", "ytcli")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}
	return configDir, nil
}

func getTokenPath(account string) (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}
	if account == "" {
		account = "default"
	}
	return filepath.Join(configDir, fmt.Sprintf("token_%s.json", account)), nil
}

func getCredsPath() (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "credentials.json"), nil
}

func loadToken(account string) (*oauth2.Token, error) {
	tokenPath, err := getTokenPath(account)
	if err != nil {
		return nil, err
	}
	
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return nil, err
	}
	
	var token oauth2.Token
	err = json.Unmarshal(data, &token)
	if err != nil {
		return nil, err
	}
	
	return &token, nil
}

func saveToken(account string, token *oauth2.Token) error {
	tokenPath, err := getTokenPath(account)
	if err != nil {
		return err
	}
	
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}
	
	return os.WriteFile(tokenPath, data, 0600)
}

func getYouTubeService(ctx *Context) (*youtube.Service, error) {
	token, err := loadToken(ctx.Account)
	if err != nil {
		return nil, fmt.Errorf("no valid token found. Please run 'yt auth login' first: %v", err)
	}
	
	config, err := getOAuthConfig()
	if err != nil {
		return nil, err
	}
	
	client := config.Client(context.Background(), token)
	service, err := youtube.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %v", err)
	}
	
	return service, nil
}

func getOAuthConfig() (*oauth2.Config, error) {
	credsPath, err := getCredsPath()
	if err != nil {
		return nil, err
	}
	
	// Try to load credentials.json from config directory
	var config *oauth2.Config
	if _, err := os.Stat(credsPath); err == nil {
		data, err := os.ReadFile(credsPath)
		if err != nil {
			return nil, err
		}
		var creds struct {
			Installed struct {
				ClientID     string   `json:"client_id"`
				ClientSecret string   `json:"client_secret"`
				RedirectURIs []string `json:"redirect_uris"`
			} `json:"installed"`
		}
		if err := json.Unmarshal(data, &creds); err != nil {
			return nil, err
		}
		config = &oauth2.Config{
			ClientID:     creds.Installed.ClientID,
			ClientSecret: creds.Installed.ClientSecret,
			Scopes: []string{
				"https://www.googleapis.com/auth/youtube",
				"https://www.googleapis.com/auth/youtube.upload",
				"https://www.googleapis.com/auth/youtube.force-ssl",
				"https://www.googleapis.com/auth/yt-analytics.readonly",
				"https://www.googleapis.com/auth/yt-analytics-monetary.readonly",
			},
			Endpoint:    oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
			RedirectURL: "http://127.0.0.1:8080/oauth2/callback",
		}
	} else {
		// No credentials file found — require the user to provide one
		fmt.Fprintf(os.Stderr, "Error: No credentials.json found at %s\n", credsPath)
		fmt.Fprintf(os.Stderr, "Download OAuth client credentials from Google Cloud Console and run:\n")
		fmt.Fprintf(os.Stderr, "  yt auth credentials <path-to-client_secret.json>\n")
		return nil, fmt.Errorf("missing credentials.json — run 'yt auth credentials <file>' first")
	}
	
	return config, nil
}