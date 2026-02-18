package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/youtube/v3"
)

type VideoCmd struct {
	List   VideoListCmd   `kong:"cmd,help='List recent videos'"`
	Search VideoSearchCmd `kong:"cmd,help='Search own videos'"`
	Upload VideoUploadCmd `kong:"cmd,help='Upload video'"`
	Update VideoUpdateCmd `kong:"cmd,help='Update video metadata'"`
	Delete VideoDeleteCmd `kong:"cmd,help='Delete video'"`
}

type VideoListCmd struct {
	Max int `kong:"help='Maximum number of videos to list',default=10"`
	OutputFormat
}

type VideoSearchCmd struct {
	Query string `kong:"arg,help='Search query'"`
	Max   int    `kong:"help='Maximum number of results',default=10"`
	OutputFormat
}

type VideoUploadCmd struct {
	File        string `kong:"arg,help='Video file path or URL'"`
	Title       string `kong:"help='Video title'"`
	Description string `kong:"help='Video description',default='Uploaded with ytcli'"`
	Tags        string `kong:"help='Comma-separated tags'"`
	Privacy     string `kong:"help='Privacy status: private, unlisted, public',default='private'"`
	CategoryID  string `kong:"help='Video category ID (default: 22 - People & Blogs)',default='22'"`
	Language    string `kong:"help='Video language',default='en'"`
	Thumbnail   string `kong:"help='Thumbnail image path or URL'"`
	MetaJSON    string `kong:"help='JSON file with video metadata'"`
	ChunkSize   int    `kong:"help='Upload chunk size in MB',default=16"`
	RateLimit   int    `kong:"help='Rate limit upload in Kbps (0 = no limit)',default=0"`
	Notify      bool   `kong:"help='Notify subscribers',default=true"`
	OutputFormat
}

type VideoUpdateCmd struct {
	ID          string `kong:"arg,help='Video ID'"`
	Title       string `kong:"help='New video title'"`
	Description string `kong:"help='New video description'"`
	Tags        string `kong:"help='New comma-separated tags'"`
	Privacy     string `kong:"help='New privacy status: private, unlisted, public'"`
	CategoryID  string `kong:"help='New video category ID'"`
	OutputFormat
}

type VideoDeleteCmd struct {
	ID string `kong:"arg,help='Video ID'"`
}

// VideoMeta represents video metadata structure (similar to youtubeuploader)
type VideoMeta struct {
	Title                   string            `json:"title,omitempty"`
	Description             string            `json:"description,omitempty"`
	Tags                    []string          `json:"tags,omitempty"`
	PrivacyStatus           string            `json:"privacyStatus,omitempty"`
	CategoryID              string            `json:"categoryId,omitempty"`
	Language                string            `json:"language,omitempty"`
	MadeForKids             bool              `json:"madeForKids,omitempty"`
	Embeddable              bool              `json:"embeddable,omitempty"`
	License                 string            `json:"license,omitempty"`
	PublicStatsViewable     bool              `json:"publicStatsViewable,omitempty"`
	PublishAt               *time.Time        `json:"publishAt,omitempty"`
	RecordingDate           *time.Time        `json:"recordingDate,omitempty"`
	Localizations           map[string]*youtube.VideoLocalization `json:"localizations,omitempty"`
	ContainsSyntheticMedia  bool              `json:"containsSyntheticMedia,omitempty"`
}

func (cmd *VideoListCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get channel to find uploads playlist
	channelsCall := service.Channels.List([]string{"contentDetails"}).Mine(true)
	channelsResp, err := channelsCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get channel info: %v", err)
	}

	if len(channelsResp.Items) == 0 {
		return fmt.Errorf("no channel found")
	}

	uploadsPlaylistID := channelsResp.Items[0].ContentDetails.RelatedPlaylists.Uploads

	// Get videos from uploads playlist
	playlistCall := service.PlaylistItems.List([]string{"snippet"}).
		PlaylistId(uploadsPlaylistID).
		MaxResults(int64(cmd.Max))
	
	playlistResp, err := playlistCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get videos: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(playlistResp.Items)
	}

	if len(playlistResp.Items) == 0 {
		fmt.Println("No videos found")
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Video ID", "Title", "Published", "Privacy"})
	table.SetAutoWrapText(false)

	for _, item := range playlistResp.Items {
		// Parse published date
		published, _ := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
		publishedStr := published.Format("2006-01-02 15:04")

		table.Append([]string{
			item.Snippet.ResourceId.VideoId,
			truncateText(item.Snippet.Title, 50),
			publishedStr,
			"Unknown", // Privacy not available in playlist items
		})
	}

	table.Render()
	return nil
}

func (cmd *VideoSearchCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Search for videos on the authenticated channel
	searchCall := service.Search.List([]string{"id", "snippet"}).
		ForMine(true).
		Type("video").
		Q(cmd.Query).
		MaxResults(int64(cmd.Max))

	searchResp, err := searchCall.Do()
	if err != nil {
		return fmt.Errorf("failed to search videos: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(searchResp.Items)
	}

	if len(searchResp.Items) == 0 {
		fmt.Printf("No videos found for query: %s\\n", cmd.Query)
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Video ID", "Title", "Published"})
	table.SetAutoWrapText(false)

	for _, item := range searchResp.Items {
		// Parse published date
		published, _ := time.Parse(time.RFC3339, item.Snippet.PublishedAt)
		publishedStr := published.Format("2006-01-02 15:04")

		table.Append([]string{
			item.Id.VideoId,
			truncateText(item.Snippet.Title, 60),
			publishedStr,
		})
	}

	table.Render()
	return nil
}

func (cmd *VideoUploadCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Open video file/URL
	reader, fileSize, err := openFile(cmd.File, "video")
	if err != nil {
		return fmt.Errorf("failed to open video file: %v", err)
	}
	defer reader.Close()

	// Load metadata
	_, video, err := cmd.loadVideoMeta()
	if err != nil {
		return fmt.Errorf("failed to load video metadata: %v", err)
	}

	// Set up upload parameters
	chunkSizeBytes := cmd.ChunkSize * 1024 * 1024 // Convert MB to bytes
	if chunkSizeBytes <= 0 {
		chunkSizeBytes = googleapi.DefaultUploadChunkSize
	}

	fmt.Printf("Uploading video: %s\\n", cmd.File)
	fmt.Printf("Title: %s\\n", video.Snippet.Title)
	fmt.Printf("Size: %s\\n", formatFileSize(fileSize))
	fmt.Printf("Privacy: %s\\n", video.Status.PrivacyStatus)

	// Create upload call
	call := service.Videos.Insert([]string{"snippet", "status"}, video)
	
	// Set filename in header if it's a local file
	if !strings.HasPrefix(cmd.File, "http") && cmd.File != "-" {
		filename := filepath.Base(cmd.File)
		call.Header().Set("Slug", filename)
	}

	// Perform upload
	uploadVideo, err := call.NotifySubscribers(cmd.Notify).
		Media(reader, googleapi.ChunkSize(chunkSizeBytes)).Do()
	if err != nil {
		return fmt.Errorf("upload failed: %v", err)
	}

	fmt.Printf("\\n✅ Upload successful!\\n")
	fmt.Printf("Video ID: %s\\n", uploadVideo.Id)
	fmt.Printf("URL: https://youtube.com/watch?v=%s\\n", uploadVideo.Id)

	// Upload thumbnail if provided
	if cmd.Thumbnail != "" {
		err = cmd.uploadThumbnail(service, uploadVideo.Id)
		if err != nil {
			fmt.Printf("⚠️  Thumbnail upload failed: %v\\n", err)
		}
	}

	if cmd.JSON {
		return cmd.FormatOutput(uploadVideo)
	}

	return nil
}

func (cmd *VideoUpdateCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// First, get current video data
	getCall := service.Videos.List([]string{"snippet", "status"}).Id(cmd.ID)
	getResp, err := getCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get video: %v", err)
	}

	if len(getResp.Items) == 0 {
		return fmt.Errorf("video not found: %s", cmd.ID)
	}

	video := getResp.Items[0]

	// Update fields if provided
	if cmd.Title != "" {
		video.Snippet.Title = cmd.Title
	}
	if cmd.Description != "" {
		video.Snippet.Description = cmd.Description
	}
	if cmd.Tags != "" {
		video.Snippet.Tags = strings.Split(cmd.Tags, ",")
		// Trim whitespace
		for i, tag := range video.Snippet.Tags {
			video.Snippet.Tags[i] = strings.TrimSpace(tag)
		}
	}
	if cmd.Privacy != "" {
		video.Status.PrivacyStatus = cmd.Privacy
	}
	if cmd.CategoryID != "" {
		video.Snippet.CategoryId = cmd.CategoryID
	}

	// Update video
	updateCall := service.Videos.Update([]string{"snippet", "status"}, video)
	updatedVideo, err := updateCall.Do()
	if err != nil {
		return fmt.Errorf("failed to update video: %v", err)
	}

	fmt.Printf("✅ Video updated successfully!\\n")
	fmt.Printf("Video ID: %s\\n", updatedVideo.Id)
	fmt.Printf("Title: %s\\n", updatedVideo.Snippet.Title)

	if cmd.JSON {
		return cmd.FormatOutput(updatedVideo)
	}

	return nil
}

func (cmd *VideoDeleteCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Confirm deletion
	fmt.Printf("Are you sure you want to delete video %s? (y/N): ", cmd.ID)
	var response string
	_, err = fmt.Scanln(&response)
	if err != nil || (strings.ToLower(response) != "y" && strings.ToLower(response) != "yes") {
		fmt.Println("Deletion cancelled")
		return nil
	}

	// Delete video
	deleteCall := service.Videos.Delete(cmd.ID)
	err = deleteCall.Do()
	if err != nil {
		return fmt.Errorf("failed to delete video: %v", err)
	}

	fmt.Printf("✅ Video %s deleted successfully\\n", cmd.ID)
	return nil
}

// Helper methods
func (cmd *VideoUploadCmd) loadVideoMeta() (*VideoMeta, *youtube.Video, error) {
	videoMeta := &VideoMeta{}
	video := &youtube.Video{
		Snippet: &youtube.VideoSnippet{},
		Status:  &youtube.VideoStatus{},
	}

	// Load from JSON file if provided
	if cmd.MetaJSON != "" {
		data, err := os.ReadFile(cmd.MetaJSON)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read metadata file: %v", err)
		}

		err = json.Unmarshal(data, videoMeta)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to parse metadata file: %v", err)
		}

		// Apply metadata to video
		if videoMeta.Title != "" {
			video.Snippet.Title = videoMeta.Title
		}
		if videoMeta.Description != "" {
			video.Snippet.Description = videoMeta.Description
		}
		if len(videoMeta.Tags) > 0 {
			video.Snippet.Tags = videoMeta.Tags
		}
		if videoMeta.PrivacyStatus != "" {
			video.Status.PrivacyStatus = videoMeta.PrivacyStatus
		}
		if videoMeta.CategoryID != "" {
			video.Snippet.CategoryId = videoMeta.CategoryID
		}
		if videoMeta.Language != "" {
			video.Snippet.DefaultLanguage = videoMeta.Language
		}
	}

	// Override with command-line flags
	if cmd.Title != "" {
		video.Snippet.Title = cmd.Title
	}
	if cmd.Description != "" {
		video.Snippet.Description = cmd.Description
	}
	if cmd.Tags != "" {
		tags := strings.Split(cmd.Tags, ",")
		for i, tag := range tags {
			tags[i] = strings.TrimSpace(tag)
		}
		video.Snippet.Tags = tags
	}
	if cmd.Privacy != "" {
		video.Status.PrivacyStatus = cmd.Privacy
	}
	if cmd.CategoryID != "" {
		video.Snippet.CategoryId = cmd.CategoryID
	}
	if cmd.Language != "" {
		video.Snippet.DefaultLanguage = cmd.Language
	}

	// Set default title if none provided
	if video.Snippet.Title == "" {
		if cmd.File == "-" {
			video.Snippet.Title = "Video uploaded with ytcli"
		} else if strings.HasPrefix(cmd.File, "http") {
			video.Snippet.Title = "Video uploaded from URL"
		} else {
			// Use filename without extension as title
			base := filepath.Base(cmd.File)
			if dotIndex := strings.LastIndex(base, "."); dotIndex != -1 {
				video.Snippet.Title = base[:dotIndex]
			} else {
				video.Snippet.Title = base
			}
		}
	}

	return videoMeta, video, nil
}

func (cmd *VideoUploadCmd) uploadThumbnail(service *youtube.Service, videoID string) error {
	reader, _, err := openFile(cmd.Thumbnail, "image")
	if err != nil {
		return err
	}
	defer reader.Close()

	fmt.Printf("Uploading thumbnail: %s\\n", cmd.Thumbnail)
	_, err = service.Thumbnails.Set(videoID).Media(reader).Do()
	if err != nil {
		return err
	}

	fmt.Println("✅ Thumbnail uploaded successfully")
	return nil
}

func openFile(filepath string, mediaType string) (io.ReadCloser, int64, error) {
	var reader io.ReadCloser
	var fileSize int64

	if strings.HasPrefix(filepath, "http") {
		// Handle URL
		resp, err := http.Head(filepath)
		if err != nil {
			return nil, 0, err
		}
		
		contentLengthStr := resp.Header.Get("Content-Length")
		if contentLengthStr != "" {
			fileSize, _ = strconv.ParseInt(contentLengthStr, 10, 64)
		}

		// Get the actual content
		resp, err = http.Get(filepath)
		if err != nil {
			return nil, 0, err
		}
		
		if resp.ContentLength > 0 {
			fileSize = resp.ContentLength
		}
		reader = resp.Body
	} else if filepath == "-" {
		// Handle stdin
		reader = os.Stdin
		fileSize = -1 // Unknown size
	} else {
		// Handle local file
		file, err := os.Open(filepath)
		if err != nil {
			return nil, 0, err
		}

		fileInfo, err := file.Stat()
		if err != nil {
			file.Close()
			return nil, 0, err
		}

		reader = file
		fileSize = fileInfo.Size()

		// Basic content type validation
		if mediaType == "video" && fileSize > 0 {
			// Check if it looks like a video file
			validExts := []string{".mp4", ".mov", ".avi", ".mkv", ".webm", ".flv", ".wmv", ".m4v"}
			ext := ""
			if dotIndex := strings.LastIndex(filepath, "."); dotIndex != -1 {
				ext = strings.ToLower(filepath[dotIndex:])
			}
			isValid := false
			for _, validExt := range validExts {
				if ext == validExt {
					isValid = true
					break
				}
			}
			if !isValid {
				fmt.Printf("⚠️  Warning: File '%s' may not be a video file\\n", filepath)
			}
		}
	}

	return reader, fileSize, nil
}

func formatFileSize(bytes int64) string {
	if bytes < 0 {
		return "Unknown"
	}
	
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}