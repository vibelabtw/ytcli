package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

type AnalyticsCmd struct {
	Overview AnalyticsOverviewCmd `kong:"cmd,help='Basic channel analytics'"`
}

type AnalyticsOverviewCmd struct {
	Days int `kong:"help='Number of days to analyze',default=30"`
	OutputFormat
}

func (cmd *AnalyticsOverviewCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get channel statistics
	call := service.Channels.List([]string{"statistics", "snippet"}).Mine(true)
	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to get channel statistics: %v", err)
	}

	if len(resp.Items) == 0 {
		return fmt.Errorf("no channel found")
	}

	channel := resp.Items[0]
	stats := channel.Statistics

	if cmd.JSON {
		return cmd.FormatOutput(channel)
	}

	// Display analytics overview
	fmt.Printf("📊 Channel Analytics Overview\\n")
	fmt.Printf("Channel: %s\\n\\n", channel.Snippet.Title)

	// Create overview table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Metric", "Count"})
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

	// Add statistics
	if stats.SubscriberCount > 0 {
		table.Append([]string{"Total Subscribers", formatLargeNumber(int64(stats.SubscriberCount))})
	}

	if stats.ViewCount > 0 {
		table.Append([]string{"Total Views", formatLargeNumber(int64(stats.ViewCount))})
	}

	if stats.VideoCount > 0 {
		table.Append([]string{"Total Videos", formatLargeNumber(int64(stats.VideoCount))})
	}

	if stats.HiddenSubscriberCount {
		table.Append([]string{"Subscriber Count", "Hidden"})
	}

	table.Render()

	fmt.Printf("\\nℹ️  Note: YouTube Analytics API requires additional setup.\\n")
	fmt.Printf("For detailed analytics (views, revenue, demographics), you'll need:\\n")
	fmt.Printf("1. Enable YouTube Analytics API in Google Cloud Console\\n")
	fmt.Printf("2. Request additional OAuth scopes\\n")
	fmt.Printf("3. Implement YouTube Analytics API calls\\n")

	return nil
}

// Recent videos performance (using basic API data)
func (cmd *AnalyticsOverviewCmd) getRecentVideosStats(service interface{}) error {
	fmt.Printf("\\n📈 Recent Video Performance (Last %d days)\\n", cmd.Days)
	
	// This would require YouTube Analytics API for detailed metrics
	// For now, we can show basic info from regular API
	fmt.Printf("⚠️  Detailed video analytics require YouTube Analytics API setup\\n")
	
	return nil
}

func formatLargeNumber(num int64) string {
	if num < 1000 {
		return fmt.Sprintf("%d", num)
	} else if num < 1000000 {
		return fmt.Sprintf("%.1fK", float64(num)/1000)
	} else if num < 1000000000 {
		return fmt.Sprintf("%.1fM", float64(num)/1000000)
	} else {
		return fmt.Sprintf("%.1fB", float64(num)/1000000000)
	}
}