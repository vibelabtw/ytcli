package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

type ChannelCmd struct {
	Info ChannelInfoCmd `kong:"cmd,help='Show channel information'"`
}

type ChannelInfoCmd struct {
	OutputFormat
}

func (cmd *ChannelInfoCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get channel info
	call := service.Channels.List([]string{"snippet", "statistics", "contentDetails", "brandingSettings"}).Mine(true)
	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get channel info: %v", err)
	}

	if len(resp.Items) == 0 {
		return fmt.Errorf("no channel found for authenticated account")
	}

	channel := resp.Items[0]

	if cmd.JSON {
		return cmd.FormatOutput(channel)
	}

	// Create table output
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Property", "Value"})
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetBorder(false)
	table.SetTablePadding("\\t")
	table.SetNoWhiteSpace(true)

	// Basic info
	table.Append([]string{"Channel ID", channel.Id})
	table.Append([]string{"Title", channel.Snippet.Title})
	table.Append([]string{"Description", truncateText(channel.Snippet.Description, 100)})
	table.Append([]string{"Country", channel.Snippet.Country})
	table.Append([]string{"Language", channel.Snippet.DefaultLanguage})
	table.Append([]string{"Created", channel.Snippet.PublishedAt})

	// Statistics
	if channel.Statistics != nil {
		table.Append([]string{"Subscribers", formatNumber(fmt.Sprintf("%d", channel.Statistics.SubscriberCount))})
		table.Append([]string{"Total Views", formatNumber(fmt.Sprintf("%d", channel.Statistics.ViewCount))})
		table.Append([]string{"Total Videos", formatNumber(fmt.Sprintf("%d", channel.Statistics.VideoCount))})
	}

	// Channel URLs
	if channel.Snippet.CustomUrl != "" {
		table.Append([]string{"Custom URL", "https://youtube.com/" + channel.Snippet.CustomUrl})
	}

	// Uploads playlist
	if channel.ContentDetails != nil && channel.ContentDetails.RelatedPlaylists != nil {
		table.Append([]string{"Uploads Playlist", channel.ContentDetails.RelatedPlaylists.Uploads})
	}

	table.Render()
	return nil
}

func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

func formatNumber(numStr string) string {
	if numStr == "" {
		return "N/A"
	}
	return numStr
}