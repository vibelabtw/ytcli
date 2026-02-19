package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/youtube/v3"
)

type PlaylistCmd struct {
	List     PlaylistListCmd     `kong:"cmd,help='List playlists'"`
	Create   PlaylistCreateCmd   `kong:"cmd,help='Create playlist'"`
	Update   PlaylistUpdateCmd   `kong:"cmd,help='Update playlist'"`
	Delete   PlaylistDeleteCmd   `kong:"cmd,help='Delete playlist'"`
	Add      PlaylistAddCmd      `kong:"cmd,help='Add video to playlist'"`
	Remove   PlaylistRemoveCmd   `kong:"cmd,help='Remove video from playlist'"`
	Items    PlaylistItemsCmd    `kong:"cmd,help='List videos in playlist'"`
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
	Position   int    `kong:"help='Position to insert video (0 = first, -1 = last)',default=-1"`
	OutputFormat
}

type PlaylistUpdateCmd struct {
	PlaylistID  string `kong:"arg,help='Playlist ID'"`
	Name        string `kong:"help='New playlist name'"`
	Description string `kong:"help='New playlist description'"`
	Privacy     string `kong:"help='New privacy status: private, unlisted, public'"`
	OutputFormat
}

type PlaylistDeleteCmd struct {
	PlaylistID string `kong:"arg,help='Playlist ID to delete'"`
	Force      bool   `kong:"help='Skip confirmation prompt',default=false"`
}

type PlaylistRemoveCmd struct {
	PlaylistItemID string `kong:"arg,help='Playlist item ID (not video ID)'"`
	Force          bool   `kong:"help='Skip confirmation prompt',default=false"`
}

type PlaylistItemsCmd struct {
	PlaylistID string `kong:"arg,help='Playlist ID'"`
	Max        int    `kong:"help='Maximum number of videos to list',default=50"`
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

	fmt.Printf("✅ Playlist created successfully!\n")
	fmt.Printf("Playlist ID: %s\n", createdPlaylist.Id)
	fmt.Printf("Title: %s\n", createdPlaylist.Snippet.Title)
	fmt.Printf("Privacy: %s\n", createdPlaylist.Status.PrivacyStatus)
	fmt.Printf("URL: https://youtube.com/playlist?list=%s\n", createdPlaylist.Id)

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

	// Set position if specified
	if cmd.Position >= 0 {
		playlistItem.Snippet.Position = int64(cmd.Position)
	}

	insertCall := service.PlaylistItems.Insert([]string{"snippet"}, playlistItem)
	insertedItem, err := insertCall.Do()
	if err != nil {
		return fmt.Errorf("failed to add video to playlist: %v", err)
	}

	fmt.Printf("✅ Video added to playlist successfully!\n")
	fmt.Printf("Video: %s\n", video.Snippet.Title)
	fmt.Printf("Playlist: %s\n", playlist.Snippet.Title)
	fmt.Printf("Position: %d\n", insertedItem.Snippet.Position+1)

	if cmd.JSON {
		return cmd.FormatOutput(insertedItem)
	}

	return nil
}

func (cmd *PlaylistUpdateCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get existing playlist
	call := service.Playlists.List([]string{"snippet", "status"}).Id(cmd.PlaylistID)
	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist: %v", err)
	}

	if len(resp.Items) == 0 {
		return fmt.Errorf("playlist not found: %s", cmd.PlaylistID)
	}

	existing := resp.Items[0]

	// Build update playlist
	playlist := &youtube.Playlist{
		Id: cmd.PlaylistID,
		Snippet: &youtube.PlaylistSnippet{
			Title:       existing.Snippet.Title,
			Description: existing.Snippet.Description,
		},
		Status: &youtube.PlaylistStatus{
			PrivacyStatus: existing.Status.PrivacyStatus,
		},
	}

	// Apply updates
	if cmd.Name != "" {
		playlist.Snippet.Title = cmd.Name
	}
	if cmd.Description != "" {
		playlist.Snippet.Description = cmd.Description
	}
	if cmd.Privacy != "" {
		playlist.Status.PrivacyStatus = cmd.Privacy
	}

	updateCall := service.Playlists.Update([]string{"snippet", "status"}, playlist)
	updatedPlaylist, err := updateCall.Do()
	if err != nil {
		return fmt.Errorf("failed to update playlist: %v", err)
	}

	fmt.Printf("✅ Playlist updated successfully!\n")
	fmt.Printf("Playlist ID: %s\n", updatedPlaylist.Id)
	fmt.Printf("Title: %s\n", updatedPlaylist.Snippet.Title)
	fmt.Printf("Privacy: %s\n", updatedPlaylist.Status.PrivacyStatus)

	if cmd.JSON {
		return cmd.FormatOutput(updatedPlaylist)
	}

	return nil
}

func (cmd *PlaylistDeleteCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get playlist info for confirmation
	call := service.Playlists.List([]string{"snippet"}).Id(cmd.PlaylistID)
	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist: %v", err)
	}

	if len(resp.Items) == 0 {
		return fmt.Errorf("playlist not found: %s", cmd.PlaylistID)
	}

	playlist := resp.Items[0]

	// Confirm deletion
	if !cmd.Force {
		fmt.Printf("Are you sure you want to delete playlist '%s'? (y/N): ", playlist.Snippet.Title)
		var response string
		_, err = fmt.Scanln(&response)
		if err != nil || (response != "y" && response != "yes" && response != "Y" && response != "YES") {
			fmt.Println("Deletion cancelled")
			return nil
		}
	}

	deleteCall := service.Playlists.Delete(cmd.PlaylistID)
	err = deleteCall.Do()
	if err != nil {
		return fmt.Errorf("failed to delete playlist: %v", err)
	}

	fmt.Printf("✅ Playlist '%s' deleted successfully\n", playlist.Snippet.Title)
	return nil
}

func (cmd *PlaylistRemoveCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get item info for confirmation
	call := service.PlaylistItems.List([]string{"snippet"}).Id(cmd.PlaylistItemID)
	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist item: %v", err)
	}

	if len(resp.Items) == 0 {
		return fmt.Errorf("playlist item not found: %s", cmd.PlaylistItemID)
	}

	item := resp.Items[0]
	videoTitle := item.Snippet.Title

	// Confirm deletion
	if !cmd.Force {
		fmt.Printf("Are you sure you want to remove '%s' from playlist? (y/N): ", videoTitle)
		var response string
		_, err = fmt.Scanln(&response)
		if err != nil || (response != "y" && response != "yes" && response != "Y" && response != "YES") {
			fmt.Println("Removal cancelled")
			return nil
		}
	}

	deleteCall := service.PlaylistItems.Delete(cmd.PlaylistItemID)
	err = deleteCall.Do()
	if err != nil {
		return fmt.Errorf("failed to remove video from playlist: %v", err)
	}

	fmt.Printf("✅ Video '%s' removed from playlist\n", videoTitle)
	return nil
}

func (cmd *PlaylistItemsCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get playlist info
	playlistCall := service.Playlists.List([]string{"snippet"}).Id(cmd.PlaylistID)
	playlistResp, err := playlistCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist: %v", err)
	}

	if len(playlistResp.Items) == 0 {
		return fmt.Errorf("playlist not found: %s", cmd.PlaylistID)
	}

	playlist := playlistResp.Items[0]

	// Get playlist items
	call := service.PlaylistItems.List([]string{"snippet", "contentDetails", "status"}).
		PlaylistId(cmd.PlaylistID).
		MaxResults(int64(cmd.Max))

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get playlist items: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp.Items)
	}

	if len(resp.Items) == 0 {
		fmt.Printf("No videos in playlist: %s\n", playlist.Snippet.Title)
		return nil
	}

	fmt.Printf("📋 Videos in playlist: %s\n\n", playlist.Snippet.Title)

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Item ID", "Video ID", "Title", "Position", "Privacy"})
	table.SetAutoWrapText(false)

	for _, item := range resp.Items {
		privacy := "Unknown"
		if item.Status != nil {
			privacy = item.Status.PrivacyStatus
		}

		position := "0"
		if item.Snippet.Position >= 0 {
			position = fmt.Sprintf("%d", item.Snippet.Position+1)
		}

		table.Append([]string{
			item.Id,
			item.Snippet.ResourceId.VideoId,
			truncateText(item.Snippet.Title, 40),
			position,
			privacy,
		})
	}

	table.Render()
	fmt.Printf("\nℹ️  Use 'yt playlist remove <item-id>' to remove a video\n")
	return nil
}
