package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/option"
	"google.golang.org/api/youtubeanalytics/v2"
)

type AnalyticsCmd struct {
	Overview AnalyticsOverviewCmd `kong:"cmd,help='Basic channel analytics'"`
	Report   AnalyticsReportCmd   `kong:"cmd,help='Query YouTube Analytics report'"`
	Video    AnalyticsVideoCmd    `kong:"cmd,help='Video analytics report'"`
	Revenue  AnalyticsRevenueCmd  `kong:"cmd,help='Revenue analytics (requires monetary scope)'"`
	Realtime AnalyticsRealtimeCmd `kong:"cmd,help='Real-time analytics (last 48 hours)'"`
}

// Basic overview using Data API (no Analytics API needed)
type AnalyticsOverviewCmd struct {
	Days int `kong:"help='Number of days to analyze',default=30"`
	OutputFormat
}

// Query custom analytics report
type AnalyticsReportCmd struct {
	StartDate string   `kong:"help='Start date (YYYY-MM-DD)',default=''"`
	EndDate   string   `kong:"help='End date (YYYY-MM-DD)',default=''"`
	Metrics   string   `kong:"help='Comma-separated metrics (views,likes,comments,etc)',default='views,estimatedMinutesWatched'"`
	Dimensions string  `kong:"help='Dimensions (day,month,video,etc)',default='day'"`
	Filters   string   `kong:"help='Filters (video==XXX or playlist==XXX)',default=''"`
	Sort      string   `kong:"help='Sort order (-day for descending)',default='day'"`
	MaxResults int    `kong:"help='Maximum results',default=50"`
	OutputFormat
}

// Video-specific analytics
type AnalyticsVideoCmd struct {
	VideoID   string `kong:"arg,help='Video ID'"`
	StartDate string `kong:"help='Start date (YYYY-MM-DD)',default=''"`
	EndDate   string `kong:"help='End date (YYYY-MM-DD)',default=''"`
	OutputFormat
}

// Revenue analytics
type AnalyticsRevenueCmd struct {
	StartDate string `kong:"help='Start date (YYYY-MM-DD)',default=''"`
	EndDate   string `kong:"help='End date (YYYY-MM-DD)',default=''"`
	VideoID   string `kong:"help='Filter by video ID',default=''"`
	OutputFormat
}

// Real-time analytics
type AnalyticsRealtimeCmd struct {
	Metrics string `kong:"help='Metrics (views,redViews,estimatedMinutesWatched,etc)',default='views'"`
	Filters string `kong:"help='Filters (video==XXX)',default=''"`
	OutputFormat
}

// getAnalyticsService creates a YouTube Analytics API service
func getAnalyticsService(ctx *Context) (*youtubeanalytics.Service, error) {
	token, err := loadToken(ctx.Account)
	if err != nil {
		return nil, fmt.Errorf("no valid token found. Please run 'yt auth login' first: %v", err)
	}

	config, err := getOAuthConfig()
	if err != nil {
		return nil, err
	}

	client := config.Client(context.Background(), token)
	service, err := youtubeanalytics.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube Analytics service: %v", err)
	}

	return service, nil
}

// getDefaultDateRange returns last 30 days if dates not specified
func getDefaultDateRange(startDate, endDate string) (string, string) {
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}
	if startDate == "" {
		startDate = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	}
	return startDate, endDate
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
	fmt.Printf("📊 Channel Analytics Overview\n")
	fmt.Printf("Channel: %s\n\n", channel.Snippet.Title)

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
	table.SetTablePadding("\t")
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

	fmt.Printf("\n💡 Tip: Use 'yt analytics report' for detailed analytics\n")
	fmt.Printf("   or 'yt analytics realtime' for real-time data\n")

	return nil
}

func (cmd *AnalyticsReportCmd) Run(ctx *Context) error {
	service, err := getAnalyticsService(ctx)
	if err != nil {
		return err
	}

	startDate, endDate := getDefaultDateRange(cmd.StartDate, cmd.EndDate)

	// Build the query
	call := service.Reports.Query()
	call = call.Ids("channel==MINE")
	call = call.StartDate(startDate)
	call = call.EndDate(endDate)
	call = call.Metrics(cmd.Metrics)

	if cmd.Dimensions != "" {
		call = call.Dimensions(cmd.Dimensions)
	}
	if cmd.Filters != "" {
		call = call.Filters(cmd.Filters)
	}
	if cmd.Sort != "" {
		call = call.Sort(cmd.Sort)
	}
	if cmd.MaxResults > 0 {
		call = call.MaxResults(int64(cmd.MaxResults))
	}

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to query analytics: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp)
	}

	// Display results
	fmt.Printf("📊 Analytics Report\n")
	fmt.Printf("Period: %s to %s\n", startDate, endDate)
	fmt.Printf("Metrics: %s\n", cmd.Metrics)
	if cmd.Dimensions != "" {
		fmt.Printf("Dimensions: %s\n", cmd.Dimensions)
	}
	fmt.Println()

	if resp.Rows == nil || len(resp.Rows) == 0 {
		fmt.Println("No data available for the specified period")
		return nil
	}

	// Create table with headers
	table := tablewriter.NewWriter(os.Stdout)
	headers := []string{}

	// Add dimension columns
	if resp.ColumnHeaders != nil {
		for _, col := range resp.ColumnHeaders {
			headers = append(headers, col.Name)
		}
	}
	table.SetHeader(headers)
	table.SetAutoWrapText(false)

	// Add data rows
	for _, row := range resp.Rows {
		rowStr := []string{}
		for _, val := range row {
			switch v := val.(type) {
			case string:
				rowStr = append(rowStr, v)
			case float64:
				rowStr = append(rowStr, formatNumber(v))
			default:
				rowStr = append(rowStr, fmt.Sprintf("%v", v))
			}
		}
		table.Append(rowStr)
	}

	table.Render()

	// Show totals if available
	if resp.Totals != nil && len(resp.Totals) > 0 {
		fmt.Println()
		fmt.Println("Totals:")
		for i, total := range resp.Totals {
			if i < len(resp.ColumnHeaders) {
				name := resp.ColumnHeaders[i].Name
				fmt.Printf("  %s: %v\n", name, formatTotalValue(total))
			}
		}
	}

	return nil
}

func (cmd *AnalyticsVideoCmd) Run(ctx *Context) error {
	service, err := getAnalyticsService(ctx)
	if err != nil {
		return err
	}

	startDate, endDate := getDefaultDateRange(cmd.StartDate, cmd.EndDate)

	// Query video-specific metrics
	call := service.Reports.Query()
	call = call.Ids("channel==MINE")
	call = call.StartDate(startDate)
	call = call.EndDate(endDate)
	call = call.Metrics("views,estimatedMinutesWatched,averageViewDuration,averageViewPercentage,likes,comments,shares")
	call = call.Dimensions("video")
	call = call.Filters(fmt.Sprintf("video==%s", cmd.VideoID))

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to query video analytics: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp)
	}

	// Display results
	fmt.Printf("📹 Video Analytics: %s\n", cmd.VideoID)
	fmt.Printf("Period: %s to %s\n\n", startDate, endDate)

	if resp.Rows == nil || len(resp.Rows) == 0 {
		fmt.Println("No data available for this video in the specified period")
		return nil
	}

	// Create metrics table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Metric", "Value"})
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetBorder(false)
	table.SetTablePadding("\t")
	table.SetNoWhiteSpace(true)

	// Map metrics to values
	if len(resp.Rows) > 0 && len(resp.Rows[0]) > 1 {
		row := resp.Rows[0]
		if len(resp.ColumnHeaders) > 1 {
			for i := 1; i < len(resp.ColumnHeaders); i++ {
				metricName := resp.ColumnHeaders[i].Name
				value := formatMetricValue(row[i])
				table.Append([]string{formatMetricName(metricName), value})
			}
		}
	}

	table.Render()

	return nil
}

func (cmd *AnalyticsRevenueCmd) Run(ctx *Context) error {
	service, err := getAnalyticsService(ctx)
	if err != nil {
		return err
	}

	startDate, endDate := getDefaultDateRange(cmd.StartDate, cmd.EndDate)

	// Build the query for revenue metrics
	call := service.Reports.Query()
	call = call.Ids("channel==MINE")
	call = call.StartDate(startDate)
	call = call.EndDate(endDate)
	call = call.Metrics("estimatedRevenue,estimatedAdRevenue,estimatedRedPartnerRevenue,cpm,playbackBasedCpm,monetizedPlaybacks")
	call = call.Dimensions("day")

	if cmd.VideoID != "" {
		call = call.Filters(fmt.Sprintf("video==%s", cmd.VideoID))
	}

	resp, err := call.Do()
	if err != nil {
		if strings.Contains(err.Error(), "403") {
			return fmt.Errorf("access denied: revenue data requires yt-analytics-monetary.readonly scope. Please re-authenticate with: yt auth login")
		}
		return fmt.Errorf("failed to query revenue analytics: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp)
	}

	// Display results
	fmt.Printf("💰 Revenue Analytics\n")
	fmt.Printf("Period: %s to %s\n\n", startDate, endDate)

	if resp.Rows == nil || len(resp.Rows) == 0 {
		fmt.Println("No revenue data available for the specified period")
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	headers := []string{}
	for _, col := range resp.ColumnHeaders {
		headers = append(headers, formatMetricName(col.Name))
	}
	table.SetHeader(headers)
	table.SetAutoWrapText(false)

	// Add data rows
	for _, row := range resp.Rows {
		rowStr := []string{}
		for _, val := range row {
			switch v := val.(type) {
			case string:
				rowStr = append(rowStr, v)
			case float64:
				rowStr = append(rowStr, formatCurrency(v))
			default:
				rowStr = append(rowStr, fmt.Sprintf("%v", v))
			}
		}
		table.Append(rowStr)
	}

	table.Render()

	// Show totals
	if resp.Totals != nil && len(resp.Totals) > 0 {
		fmt.Println()
		fmt.Println("Totals:")
		for i, total := range resp.Totals {
			if i < len(resp.ColumnHeaders) {
				name := formatMetricName(resp.ColumnHeaders[i].Name)
				fmt.Printf("  %s: %s\n", name, formatTotalCurrency(total))
			}
		}
	}

	return nil
}

func (cmd *AnalyticsRealtimeCmd) Run(ctx *Context) error {
	service, err := getAnalyticsService(ctx)
	if err != nil {
		return err
	}

	// Real-time data is available for the last 48 hours
	endDate := time.Now().Format("2006-01-02")
	startDate := time.Now().AddDate(0, 0, -2).Format("2006-01-02")

	call := service.Reports.Query()
	call = call.Ids("channel==MINE")
	call = call.StartDate(startDate)
	call = call.EndDate(endDate)
	call = call.Metrics(cmd.Metrics)
	call = call.Dimensions("day")

	if cmd.Filters != "" {
		call = call.Filters(cmd.Filters)
	}

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to query real-time analytics: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(resp)
	}

	// Display results
	fmt.Printf("⚡ Real-time Analytics (Last 48 Hours)\n")
	fmt.Printf("Metrics: %s\n\n", cmd.Metrics)

	if resp.Rows == nil || len(resp.Rows) == 0 {
		fmt.Println("No real-time data available")
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	headers := []string{}
	for _, col := range resp.ColumnHeaders {
		headers = append(headers, formatMetricName(col.Name))
	}
	table.SetHeader(headers)
	table.SetAutoWrapText(false)

	// Add data rows
	for _, row := range resp.Rows {
		rowStr := []string{}
		for _, val := range row {
			switch v := val.(type) {
			case string:
				rowStr = append(rowStr, v)
			case float64:
				rowStr = append(rowStr, formatNumber(v))
			default:
				rowStr = append(rowStr, fmt.Sprintf("%v", v))
			}
		}
		table.Append(rowStr)
	}

	table.Render()

	return nil
}

// Helper functions
func formatNumber(n float64) string {
	if n == float64(int64(n)) {
		return fmt.Sprintf("%d", int64(n))
	}
	return fmt.Sprintf("%.2f", n)
}

func formatCurrency(n float64) string {
	return fmt.Sprintf("$%.2f", n)
}

func formatTotalValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return formatNumber(val)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatTotalCurrency(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return formatCurrency(val)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatMetricValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		// Check if it's a duration in seconds
		if val > 60 {
			return formatDuration(int64(val))
		}
		return formatNumber(val)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatDuration(seconds int64) string {
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%dm %ds", seconds/60, seconds%60)
	}
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	return fmt.Sprintf("%dh %dm", hours, minutes)
}

func formatMetricName(name string) string {
	// Convert camelCase to readable format
	name = strings.ReplaceAll(name, "estimated", "Est.")
	name = strings.ReplaceAll(name, "Minutes", "Min")
	name = strings.ReplaceAll(name, "Percentage", "%")
	name = strings.ReplaceAll(name, "Duration", "Dur")
	name = strings.ReplaceAll(name, "average", "Avg")
	name = strings.ReplaceAll(name, "monetized", "Monetized")
	name = strings.ReplaceAll(name, "playbackBased", "Playback-")

	// Capitalize first letter
	if len(name) > 0 {
		name = strings.ToUpper(name[:1]) + name[1:]
	}

	return name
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

// parseInt64 safely parses a string to int64
func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
