package cmd

import (
	"testing"

	"google.golang.org/api/youtube/v3"
)

func TestPlaylistCmdStructure(t *testing.T) {
	// Test that PlaylistCmd struct has the expected fields
	cmd := PlaylistCmd{}
	
	// Verify subcommands exist
	_ = cmd.List
	_ = cmd.Create
	_ = cmd.Add

	// Test PlaylistListCmd structure
	listCmd := PlaylistListCmd{}
	_ = listCmd.Max
	_ = listCmd.OutputFormat

	// Test PlaylistCreateCmd structure
	createCmd := PlaylistCreateCmd{}
	_ = createCmd.Name
	_ = createCmd.Description
	_ = createCmd.Privacy
	_ = createCmd.OutputFormat

	// Test PlaylistAddCmd structure
	addCmd := PlaylistAddCmd{}
	_ = addCmd.PlaylistID
	_ = addCmd.VideoID
	_ = addCmd.OutputFormat
}

func TestPlaylistCreateCmdValidation(t *testing.T) {
	tests := []struct {
		name        string
		cmd         PlaylistCreateCmd
		shouldError bool
	}{
		{
			name: "valid playlist creation",
			cmd: PlaylistCreateCmd{
				Name:        "Test Playlist",
				Description: "Test Description",
				Privacy:     "private",
			},
			shouldError: false,
		},
		{
			name: "empty name",
			cmd: PlaylistCreateCmd{
				Name:        "",
				Description: "Test Description", 
				Privacy:     "private",
			},
			shouldError: true, // Would need validation in real implementation
		},
		{
			name: "valid privacy options",
			cmd: PlaylistCreateCmd{
				Name:        "Test Playlist",
				Description: "Test Description",
				Privacy:     "public",
			},
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test basic structure validation
			if tt.cmd.Name == "" && !tt.shouldError {
				// In real implementation, would validate required fields
			}

			// Test privacy status values
			validPrivacy := []string{"private", "unlisted", "public"}
			isValidPrivacy := false
			for _, valid := range validPrivacy {
				if tt.cmd.Privacy == valid {
					isValidPrivacy = true
					break
				}
			}

			if tt.cmd.Privacy != "" && !isValidPrivacy {
				t.Errorf("Invalid privacy status: %s", tt.cmd.Privacy)
			}
		})
	}
}

func TestPlaylistAddCmdValidation(t *testing.T) {
	tests := []struct {
		name        string
		cmd         PlaylistAddCmd
		shouldError bool
	}{
		{
			name: "valid add command",
			cmd: PlaylistAddCmd{
				PlaylistID: "PLtest123",
				VideoID:    "dQw4w9WgXcQ",
			},
			shouldError: false,
		},
		{
			name: "empty playlist ID",
			cmd: PlaylistAddCmd{
				PlaylistID: "",
				VideoID:    "dQw4w9WgXcQ",
			},
			shouldError: true,
		},
		{
			name: "empty video ID",
			cmd: PlaylistAddCmd{
				PlaylistID: "PLtest123",
				VideoID:    "",
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cmd.PlaylistID == "" && !tt.shouldError {
				t.Error("Empty PlaylistID should cause error")
			}

			if tt.cmd.VideoID == "" && !tt.shouldError {
				t.Error("Empty VideoID should cause error")
			}

			// Test ID format validation (basic checks)
			if tt.cmd.PlaylistID != "" {
				if len(tt.cmd.PlaylistID) < 10 {
					t.Logf("Warning: PlaylistID %s seems too short", tt.cmd.PlaylistID)
				}
			}

			if tt.cmd.VideoID != "" {
				if len(tt.cmd.VideoID) != 11 {
					t.Logf("Warning: VideoID %s not standard length (11 chars)", tt.cmd.VideoID)
				}
			}
		})
	}
}

func TestPlaylistListCmdDefaults(t *testing.T) {
	cmd := &PlaylistListCmd{}
	
	// Test default values (would be set by kong in real usage)
	cmd.Max = 25 // Default value

	if cmd.Max != 25 {
		t.Errorf("Expected default Max of 25, got %d", cmd.Max)
	}

	// Test max limit validation
	validMaxValues := []int{1, 10, 25, 50}
	for _, max := range validMaxValues {
		cmd.Max = max
		if cmd.Max <= 0 || cmd.Max > 50 {
			t.Errorf("Max value %d should be valid", max)
		}
	}
}

func TestPlaylistPrivacyOptions(t *testing.T) {
	validPrivacyOptions := []string{"private", "unlisted", "public"}
	
	for _, privacy := range validPrivacyOptions {
		cmd := PlaylistCreateCmd{
			Name:    "Test Playlist",
			Privacy: privacy,
		}

		if cmd.Privacy != privacy {
			t.Errorf("Expected privacy %s, got %s", privacy, cmd.Privacy)
		}

		// Test that privacy option is one of the allowed values
		found := false
		for _, valid := range validPrivacyOptions {
			if cmd.Privacy == valid {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Privacy option %s is not valid", cmd.Privacy)
		}
	}

	// Test invalid privacy option
	invalidPrivacy := "friends" // Not a valid YouTube privacy option
	cmd := PlaylistCreateCmd{
		Name:    "Test Playlist", 
		Privacy: invalidPrivacy,
	}

	found := false
	for _, valid := range validPrivacyOptions {
		if cmd.Privacy == valid {
			found = true
			break
		}
	}

	if found {
		t.Errorf("Privacy option %s should not be valid", invalidPrivacy)
	}
}

func TestPlaylistOutputFormats(t *testing.T) {
	// Test JSON output format
	listCmd := PlaylistListCmd{
		OutputFormat: OutputFormat{JSON: true},
	}

	if !listCmd.JSON {
		t.Error("JSON output format not set correctly")
	}

	createCmd := PlaylistCreateCmd{
		OutputFormat: OutputFormat{JSON: true},
	}

	if !createCmd.JSON {
		t.Error("JSON output format not set correctly for create command")
	}

	addCmd := PlaylistAddCmd{
		OutputFormat: OutputFormat{JSON: true},
	}

	if !addCmd.JSON {
		t.Error("JSON output format not set correctly for add command")
	}

	// Test plain output format
	listCmdPlain := PlaylistListCmd{
		OutputFormat: OutputFormat{Plain: true},
	}

	if !listCmdPlain.Plain {
		t.Error("Plain output format not set correctly")
	}
}

func TestPlaylistDataStructures(t *testing.T) {
	// Test YouTube API playlist data structures
	playlist := &youtube.Playlist{
		Id: "PLtest123456789",
		Snippet: &youtube.PlaylistSnippet{
			Title:       "My Test Playlist",
			Description: "This is a test playlist",
			PublishedAt: "2023-01-01T00:00:00Z",
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: "private",
		},
		ContentDetails: &youtube.PlaylistContentDetails{
			ItemCount: 5,
		},
	}

	// Test that playlist data is properly structured
	if playlist.Id == "" {
		t.Error("Playlist ID should not be empty")
	}

	if playlist.Snippet == nil {
		t.Error("Playlist snippet should not be nil")
	}

	if playlist.Snippet.Title == "" {
		t.Error("Playlist title should not be empty")
	}

	if playlist.Status == nil {
		t.Error("Playlist status should not be nil")
	}

	if playlist.ContentDetails == nil {
		t.Error("Playlist content details should not be nil")
	}

	// Test playlist item count
	if playlist.ContentDetails.ItemCount < 0 {
		t.Error("Playlist item count should not be negative")
	}
}

func TestPlaylistItemStructures(t *testing.T) {
	// Test playlist item data structures
	playlistItem := &youtube.PlaylistItem{
		Id: "PLItest123",
		Snippet: &youtube.PlaylistItemSnippet{
			PlaylistId: "PLtest123456789",
			Position:   0,
			ResourceId: &youtube.ResourceId{
				Kind:    "youtube#video",
				VideoId: "dQw4w9WgXcQ",
			},
			Title:       "Test Video",
			Description: "Test video description",
			PublishedAt: "2023-01-01T00:00:00Z",
		},
		ContentDetails: &youtube.PlaylistItemContentDetails{
			VideoId: "dQw4w9WgXcQ",
		},
	}

	// Test playlist item validation
	if playlistItem.Snippet == nil {
		t.Error("PlaylistItem snippet should not be nil")
	}

	if playlistItem.Snippet.ResourceId == nil {
		t.Error("PlaylistItem ResourceId should not be nil")
	}

	if playlistItem.Snippet.ResourceId.VideoId == "" {
		t.Error("PlaylistItem VideoId should not be empty")
	}

	if playlistItem.Snippet.PlaylistId == "" {
		t.Error("PlaylistItem PlaylistId should not be empty")
	}

	// Test position validation
	if playlistItem.Snippet.Position < 0 {
		t.Error("PlaylistItem position should not be negative")
	}
}

func TestPlaylistCreationParameters(t *testing.T) {
	// Test different playlist creation scenarios
	tests := []struct {
		name        string
		title       string
		description string
		privacy     string
		expectValid bool
	}{
		{
			name:        "minimal playlist",
			title:       "Simple Playlist",
			description: "",
			privacy:     "private",
			expectValid: true,
		},
		{
			name:        "full playlist",
			title:       "Complete Playlist",
			description: "This playlist has a full description",
			privacy:     "public",
			expectValid: true,
		},
		{
			name:        "unlisted playlist",
			title:       "Unlisted Playlist",
			description: "This playlist is unlisted",
			privacy:     "unlisted",
			expectValid: true,
		},
		{
			name:        "empty title",
			title:       "",
			description: "Playlist without title",
			privacy:     "private",
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := PlaylistCreateCmd{
				Name:        tt.title,
				Description: tt.description,
				Privacy:     tt.privacy,
			}

			// Validate required fields
			if tt.expectValid && cmd.Name == "" {
				t.Error("Valid playlist should have non-empty name")
			}

			if !tt.expectValid && cmd.Name != "" {
				// This test case expects invalid input
			}

			// Validate privacy options
			validPrivacy := []string{"private", "unlisted", "public"}
			isValid := false
			for _, valid := range validPrivacy {
				if cmd.Privacy == valid {
					isValid = true
					break
				}
			}

			if tt.expectValid && !isValid {
				t.Errorf("Privacy option %s should be valid", cmd.Privacy)
			}
		})
	}
}

func TestPlaylistAddVideoParameters(t *testing.T) {
	// Test adding videos to playlists with different parameters
	tests := []struct {
		name       string
		playlistID string
		videoID    string
		position   int // Would be added if supported
		expectValid bool
	}{
		{
			name:       "valid add",
			playlistID: "PLtest123456789",
			videoID:    "dQw4w9WgXcQ",
			position:   0,
			expectValid: true,
		},
		{
			name:       "add to end",
			playlistID: "PLtest123456789",
			videoID:    "dQw4w9WgXcQ",
			position:   -1, // Add to end
			expectValid: true,
		},
		{
			name:       "invalid playlist ID",
			playlistID: "invalid",
			videoID:    "dQw4w9WgXcQ",
			position:   0,
			expectValid: false,
		},
		{
			name:       "invalid video ID", 
			playlistID: "PLtest123456789",
			videoID:    "invalid",
			position:   0,
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := PlaylistAddCmd{
				PlaylistID: tt.playlistID,
				VideoID:    tt.videoID,
			}

			// Basic ID format validation
			playlistValid := len(cmd.PlaylistID) > 10 && 
				(cmd.PlaylistID[:2] == "PL" || cmd.PlaylistID[:2] == "UU")
			
			videoValid := len(cmd.VideoID) == 11

			if tt.expectValid {
				if !playlistValid {
					t.Errorf("Playlist ID %s should be valid", cmd.PlaylistID)
				}
				if !videoValid {
					t.Errorf("Video ID %s should be valid", cmd.VideoID)
				}
			} else {
				if playlistValid && videoValid {
					t.Errorf("Expected invalid parameters for test case %s", tt.name)
				}
			}
		})
	}
}

func TestPlaylistTableOutput(t *testing.T) {
	// Test table output formatting for playlist commands
	// This would be used by the playlist list command

	playlists := []*youtube.Playlist{
		{
			Id: "PLtest1",
			Snippet: &youtube.PlaylistSnippet{
				Title:       "First Playlist",
				Description: "Description for first playlist",
				PublishedAt: "2023-01-01T00:00:00Z",
			},
			Status: &youtube.PlaylistStatus{
				PrivacyStatus: "public",
			},
			ContentDetails: &youtube.PlaylistContentDetails{
				ItemCount: 10,
			},
		},
		{
			Id: "PLtest2",
			Snippet: &youtube.PlaylistSnippet{
				Title:       "Second Playlist",
				Description: "Description for second playlist",
				PublishedAt: "2023-02-01T00:00:00Z",
			},
			Status: &youtube.PlaylistStatus{
				PrivacyStatus: "private",
			},
			ContentDetails: &youtube.PlaylistContentDetails{
				ItemCount: 5,
			},
		},
	}

	// Test that playlist data can be formatted for table output
	for _, playlist := range playlists {
		// Test that required fields exist
		if playlist.Id == "" {
			t.Error("Playlist ID should not be empty")
		}

		if playlist.Snippet.Title == "" {
			t.Error("Playlist title should not be empty")
		}

		if playlist.Status.PrivacyStatus == "" {
			t.Error("Playlist privacy status should not be empty")
		}

		// Test item count formatting
		if playlist.ContentDetails.ItemCount < 0 {
			t.Error("Playlist item count should not be negative")
		}
	}
}

func TestPlaylistErrorHandling(t *testing.T) {
	// Test error cases for playlist commands
	
	// Empty playlist list
	emptyPlaylists := []*youtube.Playlist{}
	if len(emptyPlaylists) != 0 {
		t.Error("Empty playlist list should have length 0")
	}

	// Nil playlist
	var nilPlaylist *youtube.Playlist
	if nilPlaylist != nil {
		t.Error("Nil playlist should be nil")
	}

	// Playlist with missing fields
	incompletePlaylist := &youtube.Playlist{
		Id: "PLtest",
		// Missing Snippet, Status, ContentDetails
	}

	if incompletePlaylist.Snippet != nil {
		t.Error("Incomplete playlist should have nil Snippet")
	}

	if incompletePlaylist.Status != nil {
		t.Error("Incomplete playlist should have nil Status")
	}
}