package cmd

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/youtube/v3"
)

type CaptionCmd struct {
	List     CaptionListCmd     `kong:"cmd,help='List captions for a video'"`
	Upload   CaptionUploadCmd   `kong:"cmd,help='Upload captions for a video'"`
	Update   CaptionUpdateCmd   `kong:"cmd,help='Update captions for a video'"`
	Download CaptionDownloadCmd `kong:"cmd,help='Download captions for a video'"`
	Delete   CaptionDeleteCmd   `kong:"cmd,help='Delete a caption track'"`
}

type CaptionListCmd struct {
	VideoID string `kong:"arg,help='Video ID'"`
	OutputFormat
}

type CaptionUploadCmd struct {
	VideoID  string `kong:"arg,help='Video ID'"`
	SrtFile  string `kong:"arg,help='SRT/VTT subtitle file path'"`
	Language string `kong:"help='Language code (e.g., en, zh-TW)',required"`
	Name     string `kong:"help='Caption track name'"`
	Draft    bool   `kong:"help='Upload as draft (not published)',default=false"`
	OutputFormat
}

type CaptionUpdateCmd struct {
	CaptionID string `kong:"arg,help='Caption ID to update'"`
	SrtFile   string `kong:"arg,help='New SRT/VTT subtitle file path'"`
	Name      string `kong:"help='New caption track name'"`
	Draft     bool   `kong:"help='Set as draft (true) or publish (false)'"`
	OutputFormat
}

type CaptionDownloadCmd struct {
	VideoID  string `kong:"arg,help='Video ID'"`
	Language string `kong:"help='Language code to download (e.g., en)',default='en'"`
	Out      string `kong:"help='Output file path',default='subtitle.srt'"`
	OutputFormat
}

type CaptionDeleteCmd struct {
	CaptionID string `kong:"arg,help='Caption ID to delete'"`
}

func (cmd *CaptionListCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	captionsCall := service.Captions.List([]string{"snippet"}, cmd.VideoID)
	captionsResp, err := captionsCall.Do()
	if err != nil {
		return fmt.Errorf("failed to list captions: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(captionsResp.Items)
	}

	if len(captionsResp.Items) == 0 {
		fmt.Printf("No captions found for video: %s\n", cmd.VideoID)
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Caption ID", "Language", "Name", "Status", "Last Updated"})
	table.SetAutoWrapText(false)

	for _, caption := range captionsResp.Items {
		lastUpdated := "Unknown"
		if caption.Snippet.LastUpdated != "" {
			if t, err := time.Parse(time.RFC3339, caption.Snippet.LastUpdated); err == nil {
				lastUpdated = t.Format("2006-01-02 15:04")
			}
		}

		table.Append([]string{
			caption.Id,
			caption.Snippet.Language,
			caption.Snippet.Name,
			caption.Snippet.Status,
			lastUpdated,
		})
	}

	table.Render()
	return nil
}

func (cmd *CaptionUploadCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Check if SRT file exists
	if _, err := os.Stat(cmd.SrtFile); os.IsNotExist(err) {
		return fmt.Errorf("subtitle file not found: %s", cmd.SrtFile)
	}

	// Open SRT file
	file, err := os.Open(cmd.SrtFile)
	if err != nil {
		return fmt.Errorf("failed to open subtitle file: %v", err)
	}
	defer file.Close()

	// Create caption resource
	caption := &youtube.Caption{
		Snippet: &youtube.CaptionSnippet{
			VideoId:  cmd.VideoID,
			Language: cmd.Language,
			Name:     cmd.Name,
		},
	}

	// Set default name if not provided
	if cmd.Name == "" {
		caption.Snippet.Name = fmt.Sprintf("Subtitles - %s", cmd.Language)
	}

	fmt.Printf("Uploading captions for video %s: %s\n", cmd.VideoID, cmd.SrtFile)
	fmt.Printf("Language: %s\n", cmd.Language)
	fmt.Printf("Name: %s\n", caption.Snippet.Name)

	captionResponse, err := service.Captions.Insert([]string{"snippet"}, caption).Media(file).Do()
	if err != nil {
		return fmt.Errorf("failed to upload captions: %v", err)
	}

	fmt.Printf("✅ Captions uploaded successfully!\n")
	fmt.Printf("Caption ID: %s\n", captionResponse.Id)

	if cmd.JSON {
		return cmd.FormatOutput(captionResponse)
	}

	return nil
}

func (cmd *CaptionUpdateCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get existing caption info
	captionsCall := service.Captions.List([]string{"snippet"}, "").Id(cmd.CaptionID)
	captionsResp, err := captionsCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get caption info: %v", err)
	}

	if len(captionsResp.Items) == 0 {
		return fmt.Errorf("caption not found: %s", cmd.CaptionID)
	}

	existing := captionsResp.Items[0]

	// Build update caption
	caption := &youtube.Caption{
		Id: cmd.CaptionID,
		Snippet: &youtube.CaptionSnippet{
			VideoId:  existing.Snippet.VideoId,
			Language: existing.Snippet.Language,
			Name:     existing.Snippet.Name,
			IsDraft:  existing.Snippet.IsDraft,
		},
	}

	// Apply updates
	if cmd.Name != "" {
		caption.Snippet.Name = cmd.Name
	}
	// Draft field can be explicitly set or toggled
	caption.Snippet.IsDraft = cmd.Draft

	fmt.Printf("Updating caption: %s\n", cmd.CaptionID)
	if cmd.Name != "" {
		fmt.Printf("New name: %s\n", cmd.Name)
	}
	fmt.Printf("Draft status: %v\n", caption.Snippet.IsDraft)

	var captionResponse *youtube.Caption

	// If new file provided, upload it
	if cmd.SrtFile != "" {
		file, err := os.Open(cmd.SrtFile)
		if err != nil {
			return fmt.Errorf("failed to open subtitle file: %v", err)
		}
		defer file.Close()

		fmt.Printf("Uploading new caption file: %s\n", cmd.SrtFile)
		captionResponse, err = service.Captions.Update([]string{"snippet"}, caption).Media(file).Do()
		if err != nil {
			return fmt.Errorf("failed to update captions with file: %v", err)
		}
	} else {
		// Just update metadata (name/draft status)
		captionResponse, err = service.Captions.Update([]string{"snippet"}, caption).Do()
		if err != nil {
			return fmt.Errorf("failed to update captions: %v", err)
		}
	}

	fmt.Printf("✅ Captions updated successfully!\n")
	fmt.Printf("Caption ID: %s\n", captionResponse.Id)
	fmt.Printf("Name: %s\n", captionResponse.Snippet.Name)
	fmt.Printf("Draft: %v\n", captionResponse.Snippet.IsDraft)

	if cmd.JSON {
		return cmd.FormatOutput(captionResponse)
	}

	return nil
}

func (cmd *CaptionDownloadCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// First, list captions to find the one to download
	captionsCall := service.Captions.List([]string{"id", "snippet"}, cmd.VideoID)
	captionsResp, err := captionsCall.Do()
	if err != nil {
		return fmt.Errorf("failed to list captions: %v", err)
	}

	if len(captionsResp.Items) == 0 {
		return fmt.Errorf("no captions found for video: %s", cmd.VideoID)
	}

	// Find caption with matching language
	var targetCaptionID string
	for _, caption := range captionsResp.Items {
		if caption.Snippet.Language == cmd.Language {
			targetCaptionID = caption.Id
			break
		}
	}

	if targetCaptionID == "" {
		fmt.Printf("No captions found for language: %s\n", cmd.Language)
		fmt.Println("Available languages:")
		for _, caption := range captionsResp.Items {
			fmt.Printf("  - %s (%s)\n", caption.Snippet.Language, caption.Snippet.Name)
		}
		return nil
	}

	if cmd.JSON {
		result := map[string]string{
			"caption_id":   targetCaptionID,
			"language":     cmd.Language,
			"output_file":  cmd.Out,
		}
		return cmd.FormatOutput(result)
	}

	fmt.Printf("Downloading captions for language: %s\n", cmd.Language)

	// Download the caption
	downloadCall := service.Captions.Download(targetCaptionID).Tfmt("srt")
	resp, err := downloadCall.Download()
	if err != nil {
		return fmt.Errorf("failed to download captions: %v", err)
	}
	defer resp.Body.Close()

	// Create output file
	outFile, err := os.Create(cmd.Out)
	if err != nil {
		return fmt.Errorf("failed to create output file: %v", err)
	}
	defer outFile.Close()

	// Copy caption data
	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save captions: %v", err)
	}

	fmt.Printf("✅ Captions saved to: %s\n", cmd.Out)
	return nil
}

func (cmd *CaptionDeleteCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Confirm deletion
	fmt.Printf("Are you sure you want to delete caption %s? (y/N): ", cmd.CaptionID)
	var response string
	_, err = fmt.Scanln(&response)
	if err != nil || (response != "y" && response != "yes" && response != "Y" && response != "YES") {
		fmt.Println("Deletion cancelled")
		return nil
	}

	deleteCall := service.Captions.Delete(cmd.CaptionID)
	err = deleteCall.Do()
	if err != nil {
		return fmt.Errorf("failed to delete caption: %v", err)
	}

	fmt.Printf("✅ Caption %s deleted successfully\n", cmd.CaptionID)
	return nil
}