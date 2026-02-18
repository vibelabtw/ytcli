package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/oauth2"
)

func TestGetConfigDir(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	configDir, err := getConfigDir()
	if err != nil {
		t.Fatalf("getConfigDir failed: %v", err)
	}

	expectedPath := filepath.Join(tempHome, ".config", "ytcli")
	if configDir != expectedPath {
		t.Errorf("Expected config dir %s, got %s", expectedPath, configDir)
	}

	// Verify directory was created
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		t.Errorf("Config directory was not created")
	}
}

func TestGetTokenPath(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	tests := []struct {
		name     string
		account  string
		expected string
	}{
		{
			name:     "default account",
			account:  "",
			expected: "token_default.json",
		},
		{
			name:     "custom account",
			account:  "myaccount",
			expected: "token_myaccount.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenPath, err := getTokenPath(tt.account)
			if err != nil {
				t.Fatalf("getTokenPath failed: %v", err)
			}

			if !filepath.IsAbs(tokenPath) {
				t.Errorf("Expected absolute path, got %s", tokenPath)
			}

			expectedFile := filepath.Base(tokenPath)
			if expectedFile != tt.expected {
				t.Errorf("Expected filename %s, got %s", tt.expected, expectedFile)
			}
		})
	}
}

func TestGetCredsPath(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	credsPath, err := getCredsPath()
	if err != nil {
		t.Fatalf("getCredsPath failed: %v", err)
	}

	expectedFile := "credentials.json"
	if filepath.Base(credsPath) != expectedFile {
		t.Errorf("Expected filename %s, got %s", expectedFile, filepath.Base(credsPath))
	}

	if !filepath.IsAbs(credsPath) {
		t.Errorf("Expected absolute path, got %s", credsPath)
	}
}

func TestSaveAndLoadToken(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	testToken := &oauth2.Token{
		AccessToken:  "access_token_123",
		RefreshToken: "refresh_token_456",
		TokenType:    "Bearer",
	}

	account := "test_account"

	// Test save token
	err := saveToken(account, testToken)
	if err != nil {
		t.Fatalf("saveToken failed: %v", err)
	}

	// Test load token
	loadedToken, err := loadToken(account)
	if err != nil {
		t.Fatalf("loadToken failed: %v", err)
	}

	if loadedToken.AccessToken != testToken.AccessToken {
		t.Errorf("Expected AccessToken %s, got %s", testToken.AccessToken, loadedToken.AccessToken)
	}

	if loadedToken.RefreshToken != testToken.RefreshToken {
		t.Errorf("Expected RefreshToken %s, got %s", testToken.RefreshToken, loadedToken.RefreshToken)
	}

	if loadedToken.TokenType != testToken.TokenType {
		t.Errorf("Expected TokenType %s, got %s", testToken.TokenType, loadedToken.TokenType)
	}
}

func TestLoadTokenFileNotFound(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	_, err := loadToken("nonexistent")
	if err == nil {
		t.Error("Expected error when loading nonexistent token, got nil")
	}
}

func TestGetOAuthConfigWithFile(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	// Create config directory
	configDir := filepath.Join(tempHome, ".config", "ytcli")
	err := os.MkdirAll(configDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create config dir: %v", err)
	}

	// Create a test credentials file
	testCreds := map[string]interface{}{
		"installed": map[string]interface{}{
			"client_id":     "test_client_id_123",
			"client_secret": "test_client_secret_456",
			"redirect_uris": []string{"http://127.0.0.1:8080/oauth2/callback"},
		},
	}

	credsData, err := json.Marshal(testCreds)
	if err != nil {
		t.Fatalf("Failed to marshal test credentials: %v", err)
	}

	credsPath := filepath.Join(configDir, "credentials.json")
	err = os.WriteFile(credsPath, credsData, 0600)
	if err != nil {
		t.Fatalf("Failed to write credentials file: %v", err)
	}

	// Test getOAuthConfig
	config, err := getOAuthConfig()
	if err != nil {
		t.Fatalf("getOAuthConfig failed: %v", err)
	}

	if config.ClientID != "test_client_id_123" {
		t.Errorf("Expected ClientID test_client_id_123, got %s", config.ClientID)
	}

	if config.ClientSecret != "test_client_secret_456" {
		t.Errorf("Expected ClientSecret test_client_secret_456, got %s", config.ClientSecret)
	}

	expectedScopes := []string{
		"https://www.googleapis.com/auth/youtube",
		"https://www.googleapis.com/auth/youtube.upload",
		"https://www.googleapis.com/auth/youtube.force-ssl",
		"https://www.googleapis.com/auth/yt-analytics.readonly",
		"https://www.googleapis.com/auth/yt-analytics-monetary.readonly",
	}

	if len(config.Scopes) != len(expectedScopes) {
		t.Errorf("Expected %d scopes, got %d", len(expectedScopes), len(config.Scopes))
	}

	for i, scope := range expectedScopes {
		if i < len(config.Scopes) && config.Scopes[i] != scope {
			t.Errorf("Expected scope %s, got %s", scope, config.Scopes[i])
		}
	}

	if config.RedirectURL != "http://127.0.0.1:8080/oauth2/callback" {
		t.Errorf("Expected RedirectURL http://127.0.0.1:8080/oauth2/callback, got %s", config.RedirectURL)
	}
}

func TestGetOAuthConfigMissingFile(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory (empty)
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	_, err := getOAuthConfig()
	if err == nil {
		t.Error("Expected error when credentials.json missing, got nil")
	}

	if err.Error() != "missing credentials.json — run 'yt auth credentials <file>' first" {
		t.Errorf("Expected specific error message, got: %v", err)
	}
}

func TestGetOAuthConfigInvalidJSON(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	// Create config directory
	configDir := filepath.Join(tempHome, ".config", "ytcli")
	err := os.MkdirAll(configDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create config dir: %v", err)
	}

	// Create invalid credentials file
	credsPath := filepath.Join(configDir, "credentials.json")
	err = os.WriteFile(credsPath, []byte("{invalid json"), 0600)
	if err != nil {
		t.Fatalf("Failed to write credentials file: %v", err)
	}

	_, err = getOAuthConfig()
	if err == nil {
		t.Error("Expected error when credentials.json has invalid JSON, got nil")
	}
}

func TestOutputFormatJSON(t *testing.T) {
	format := OutputFormat{JSON: true}

	testData := map[string]interface{}{
		"test": "data",
		"num":  42,
	}

	err := format.FormatOutput(testData)
	if err != nil {
		t.Errorf("JSON format output failed: %v", err)
	}
}

func TestOutputFormatPlain(t *testing.T) {
	format := OutputFormat{Plain: true}

	testData := map[string]interface{}{
		"test": "data",
		"num":  42,
	}

	err := format.FormatOutput(testData)
	if err != nil {
		t.Errorf("Plain format output failed: %v", err)
	}
}

func TestGetYouTubeServiceNoToken(t *testing.T) {
	// Save original HOME and restore it
	originalHome := os.Getenv("HOME")
	defer os.Setenv("HOME", originalHome)

	// Set a test HOME directory (empty)
	tempHome := t.TempDir()
	os.Setenv("HOME", tempHome)

	ctx := &Context{Account: "test"}

	_, err := getYouTubeService(ctx)
	if err == nil {
		t.Error("Expected error when no token found, got nil")
	}

	if !contains(err.Error(), "no valid token found") {
		t.Errorf("Expected 'no valid token found' error, got: %v", err)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())))
}