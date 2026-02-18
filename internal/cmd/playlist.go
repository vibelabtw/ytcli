package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/youtube/v3"
)

type PlaylistCmd struct {
	List   PlaylistListCmd   `kong:"cmd,help='List playlists'"`
	Create PlaylistCreateCmd `kong:"cmd,help='Create playlist'"`
	Add    PlaylistAddCmd    `kong:"cmd,help='Add video to playlist'"`
}

type PlaylistListCmd struct {
	Max int `kong:"help='Maximum number of playlists to list',default=25"`
	OutputFormat
}

type PlaylistCreateCmd struct {
	Name        string `kong:"arg,help='Playlist name'"`
	Description string `kong:"help='Playlist description'"`
	Privacy     string `kong:"help='Privacy status: private, unlisted, public',default='private'"`
	OutputFormat
}

type PlaylistAddCmd struct {
	PlaylistID string `kong:"arg,help='Playlist ID'"`
	VideoID    string `kong:"arg,help='Video ID'"`
	OutputFormat
}

func (cmd *PlaylistListCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	call := service.Playlists.List([]string{"snippet", "status", "contentDetails"}).
		Mine(true).
		MaxResults(int64(cmd.Max))

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlists: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp.Items)
	}

	if len(resp.Items) == 0 {
		fmt.Println("No playlists found")
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Playlist ID", "Title", "Videos", "Privacy", "Created"})
	table.SetAutoWrapText(false)

	for _, playlist := range resp.Items {
		videoCount := "0"
		if playlist.ContentDetails != nil {
			videoCount = fmt.Sprintf("%d", playlist.ContentDetails.ItemCount)
		}

		privacy := "Unknown"
		if playlist.Status != nil {
			privacy = playlist.Status.PrivacyStatus
		}

		table.Append([]string{
			playlist.Id,
			truncateText(playlist.Snippet.Title, 40),
			videoCount,
			privacy,
			playlist.Snippet.PublishedAt[:10], // Just date part
		})
	}

	table.Render()
	return nil
}

func (cmd *PlaylistCreateCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	playlist := &youtube.Playlist{
		Snippet: &youtube.PlaylistSnippet{
			Title:       cmd.Name,
			Description: cmd.Description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: cmd.Privacy,
		},
	}

	call := service.Playlists.Insert([]string{"snippet", "status"}, playlist)
	createdPlaylist, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to create playlist: %v", err)
	}

	fmt.Printf("✅ Playlist created successfully!\\n")
	fmt.Printf("Playlist ID: %s\\n", createdPlaylist.Id)
	fmt.Printf("Title: %s\\n", createdPlaylist.Snippet.Title)
	fmt.Printf("Privacy: %s\\n", createdPlaylist.Status.PrivacyStatus)
	fmt.Printf("URL: https://youtube.com/playlist?list=%s\\n", createdPlaylist.Id)

	if cmd.JSON {
		return cmd.FormatOutput(createdPlaylist)
	}

	return nil
}

func (cmd *PlaylistAddCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Verify the playlist exists and we own it
	playlistCall := service.Playlists.List([]string{"snippet"}).Id(cmd.PlaylistID)
	playlistResp, err := playlistCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist: %v", err)
	}

	if len(playlistResp.Items) == 0 {
		return fmt.Errorf("playlist not found: %s", cmd.PlaylistID)
	}

	playlist := playlistResp.Items[0]

	// Verify the video exists
	videoCall := service.Videos.List([]string{"snippet"}).Id(cmd.VideoID)
	videoResp, err := videoCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get video: %v", err)
	}

	if len(videoResp.Items) == 0 {
		return fmt.Errorf("video not found: %s", cmd.VideoID)
	}

	video := videoResp.Items[0]

	// Add video to playlist
	playlistItem := &youtube.PlaylistItem{
		Snippet: &youtube.PlaylistItemSnippet{
			PlaylistId: cmd.PlaylistID,
			ResourceId: &youtube.ResourceId{
				Kind:    "youtube#video",
				VideoId: cmd.VideoID,
			},
		},
	}

	insertCall := service.PlaylistItems.Insert([]string{"snippet"}, playlistItem)
	insertedItem, err := insertCall.Do()
	if err != nil {
		return fmt.Errorf("failed to add video to playlist: %v", err)
	}

	fmt.Printf("✅ Video added to playlist successfully!\\n")
	fmt.Printf("Video: %s\\n", video.Snippet.Title)
	fmt.Printf("Playlist: %s\\n", playlist.Snippet.Title)
	fmt.Printf("Position: %d\\n", insertedItem.Snippet.Position+1)

	if cmd.JSON {
		return cmd.FormatOutput(insertedItem)
	}

	return nil
}