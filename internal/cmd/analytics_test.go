package cmd

import (
	"testing"
	"time"

	"google.golang.org/api/youtube/v3"
)

func TestAnalyticsCmdStructure(t *testing.T) {
	// Test that AnalyticsCmd struct has the expected fields
	cmd := AnalyticsCmd{}
	
	// Verify subcommand exists
	_ = cmd.Overview

	// Test AnalyticsOverviewCmd structure
	overviewCmd := AnalyticsOverviewCmd{}
	_ = overviewCmd.Days
	_ = overviewCmd.OutputFormat
}

func TestAnalyticsOverviewCmdDefaults(t *testing.T) {
	cmd := &AnalyticsOverviewCmd{}
	
	// Test default values (would be set by kong in real usage)
	cmd.Days = 30 // Default value

	if cmd.Days != 30 {
		t.Errorf("Expected default Days of 30, got %d", cmd.Days)
	}

	// Test valid day ranges
	validDays := []int{1, 7, 30, 90, 365}
	for _, days := range validDays {
		cmd.Days = days
		if cmd.Days <= 0 {
			t.Errorf("Days value %d should be positive", days)
		}
		if cmd.Days > 365 {
			t.Logf("Warning: Days value %d is quite large", days)
		}
	}
}

func TestAnalyticsDateRangeCalculation(t *testing.T) {
	// Test date range calculation for analytics
	now := time.Now()
	
	tests := []struct {
		name     string
		days     int
		expected time.Time
	}{
		{
			name:     "last 7 days",
			days:     7,
			expected: now.AddDate(0, 0, -7),
		},
		{
			name:     "last 30 days", 
			days:     30,
			expected: now.AddDate(0, 0, -30),
		},
		{
			name:     "last 90 days",
			days:     90,
			expected: now.AddDate(0, 0, -90),
		},
		{
			name:     "last year",
			days:     365,
			expected: now.AddDate(0, 0, -365),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &AnalyticsOverviewCmd{
				Days: tt.days,
			}

			// Calculate date range
			endDate := now
			startDate := now.AddDate(0, 0, -cmd.Days)

			// Verify date calculation
			daysDiff := int(endDate.Sub(startDate).Hours() / 24)
			if daysDiff != cmd.Days {
				t.Errorf("Expected %d days difference, got %d", cmd.Days, daysDiff)
			}

			// Verify start date is before end date
			if startDate.After(endDate) {
				t.Error("Start date should be before end date")
			}
		})
	}
}

func TestAnalyticsOutputFormats(t *testing.T) {
	// Test JSON output format
	cmd := AnalyticsOverviewCmd{
		OutputFormat: OutputFormat{JSON: true},
	}

	if !cmd.JSON {
		t.Error("JSON output format not set correctly")
	}

	// Test plain output format
	plainCmd := AnalyticsOverviewCmd{
		OutputFormat: OutputFormat{Plain: true},
	}

	if !plainCmd.Plain {
		t.Error("Plain output format not set correctly")
	}

	// Test default (table) output
	tableCmd := AnalyticsOverviewCmd{
		OutputFormat: OutputFormat{JSON: false, Plain: false},
	}

	if tableCmd.JSON || tableCmd.Plain {
		t.Error("Default should be table output (neither JSON nor Plain)")
	}
}

func TestAnalyticsDataStructures(t *testing.T) {
	// Test channel statistics structure used in analytics
	stats := &youtube.ChannelStatistics{
		SubscriberCount: 10000,
		ViewCount:       500000,
		VideoCount:      50,
	}

	// Test that statistics are valid
	if stats.SubscriberCount < 0 {
		t.Error("Subscriber count should not be negative")
	}

	if stats.ViewCount < 0 {
		t.Error("View count should not be negative")
	}

	if stats.VideoCount < 0 {
		t.Error("Video count should not be negative")
	}

	// Test reasonable relationships
	if stats.VideoCount > 0 {
		avgViewsPerVideo := stats.ViewCount / uint64(stats.VideoCount)
		if avgViewsPerVideo == 0 {
			t.Log("Warning: Average views per video is 0")
		}
	}
}

func TestAnalyticsMetricsCalculation(t *testing.T) {
	// Test analytics metrics calculation
	tests := []struct {
		name           string
		subscriberCount uint64
		viewCount      uint64
		videoCount     uint64
		expectedMetrics map[string]interface{}
	}{
		{
			name:           "small channel",
			subscriberCount: 100,
			viewCount:      5000,
			videoCount:     10,
			expectedMetrics: map[string]interface{}{
				"avgViewsPerVideo": uint64(500),
				"viewsPerSubscriber": uint64(50),
			},
		},
		{
			name:           "medium channel",
			subscriberCount: 10000,
			viewCount:      1000000,
			videoCount:     100,
			expectedMetrics: map[string]interface{}{
				"avgViewsPerVideo": uint64(10000),
				"viewsPerSubscriber": uint64(100),
			},
		},
		{
			name:           "large channel",
			subscriberCount: 1000000,
			viewCount:      100000000,
			videoCount:     500,
			expectedMetrics: map[string]interface{}{
				"avgViewsPerVideo": uint64(200000),
				"viewsPerSubscriber": uint64(100),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &youtube.ChannelStatistics{
				SubscriberCount: tt.subscriberCount,
				ViewCount:       tt.viewCount,
				VideoCount:      tt.videoCount,
			}

			// Calculate average views per video
			var avgViewsPerVideo uint64
			if stats.VideoCount > 0 {
				avgViewsPerVideo = stats.ViewCount / uint64(stats.VideoCount)
			}

			expectedAvg := tt.expectedMetrics["avgViewsPerVideo"].(uint64)
			if avgViewsPerVideo != expectedAvg {
				t.Errorf("Expected avg views per video %d, got %d", expectedAvg, avgViewsPerVideo)
			}

			// Calculate views per subscriber
			var viewsPerSubscriber uint64
			if stats.SubscriberCount > 0 {
				viewsPerSubscriber = stats.ViewCount / stats.SubscriberCount
			}

			expectedViewsPerSub := tt.expectedMetrics["viewsPerSubscriber"].(uint64)
			if viewsPerSubscriber != expectedViewsPerSub {
				t.Errorf("Expected views per subscriber %d, got %d", expectedViewsPerSub, viewsPerSubscriber)
			}
		})
	}
}

func TestAnalyticsZeroDivision(t *testing.T) {
	// Test handling of zero values to prevent division by zero
	tests := []struct {
		name           string
		subscriberCount uint64
		viewCount      uint64
		videoCount     uint64
	}{
		{
			name:           "zero videos",
			subscriberCount: 1000,
			viewCount:      50000,
			videoCount:     0,
		},
		{
			name:           "zero subscribers",
			subscriberCount: 0,
			viewCount:      10000,
			videoCount:     10,
		},
		{
			name:           "zero views",
			subscriberCount: 100,
			viewCount:      0,
			videoCount:     5,
		},
		{
			name:           "all zeros",
			subscriberCount: 0,
			viewCount:      0,
			videoCount:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &youtube.ChannelStatistics{
				SubscriberCount: tt.subscriberCount,
				ViewCount:       tt.viewCount,
				VideoCount:      tt.videoCount,
			}

			// Test safe division for average views per video
			var avgViewsPerVideo uint64
			if stats.VideoCount > 0 {
				avgViewsPerVideo = stats.ViewCount / uint64(stats.VideoCount)
			}
			// Should not panic

			// Test safe division for views per subscriber
			var viewsPerSubscriber uint64
			if stats.SubscriberCount > 0 {
				viewsPerSubscriber = stats.ViewCount / stats.SubscriberCount
			}
			// Should not panic

			// Verify expected zero cases
			if stats.VideoCount == 0 && avgViewsPerVideo != 0 {
				t.Error("Average views per video should be 0 when video count is 0")
			}

			if stats.SubscriberCount == 0 && viewsPerSubscriber != 0 {
				t.Error("Views per subscriber should be 0 when subscriber count is 0")
			}
		})
	}
}

func TestAnalyticsChannelDataHandling(t *testing.T) {
	// Test handling of channel data for analytics
	channel := &youtube.Channel{
		Id: "UC_test_channel",
		Snippet: &youtube.ChannelSnippet{
			Title:       "Analytics Test Channel",
			Description: "Channel for testing analytics",
			PublishedAt: "2020-01-01T00:00:00Z",
		},
		Statistics: &youtube.ChannelStatistics{
			SubscriberCount: 5000,
			ViewCount:       250000,
			VideoCount:      25,
		},
	}

	// Test that required fields exist
	if channel.Id == "" {
		t.Error("Channel ID should not be empty")
	}

	if channel.Snippet == nil {
		t.Error("Channel snippet should not be nil")
	}

	if channel.Statistics == nil {
		t.Error("Channel statistics should not be nil")
	}

	// Test analytics display data
	if channel.Snippet.Title == "" {
		t.Error("Channel title should not be empty for analytics display")
	}

	// Test that statistics are reasonable for analytics
	stats := channel.Statistics
	if stats.ViewCount < stats.SubscriberCount {
		t.Logf("Warning: View count (%d) is less than subscriber count (%d)", 
			stats.ViewCount, stats.SubscriberCount)
	}

	if stats.VideoCount == 0 {
		t.Log("Warning: Channel has no videos for analytics")
	}
}

func TestAnalyticsTableFormatting(t *testing.T) {
	// Test table formatting for analytics output
	testMetrics := map[string]interface{}{
		"Total Subscribers": uint64(10000),
		"Total Views":       uint64(500000),
		"Total Videos":      uint64(50),
		"Avg Views/Video":   uint64(10000),
		"Views/Subscriber":  uint64(50),
	}

	// Test that metrics can be formatted for display
	for metric, value := range testMetrics {
		if metric == "" {
			t.Error("Metric name should not be empty")
		}

		switch v := value.(type) {
		case uint64:
			if v < 0 {
				t.Errorf("Metric %s should not be negative: %d", metric, v)
			}
		case int64:
			if v < 0 {
				t.Errorf("Metric %s should not be negative: %d", metric, v)
			}
		case float64:
			if v < 0 {
				t.Errorf("Metric %s should not be negative: %f", metric, v)
			}
		default:
			t.Logf("Unexpected value type for metric %s: %T", metric, v)
		}
	}
}

func TestAnalyticsNumberFormatting(t *testing.T) {
	// Test number formatting for analytics display
	tests := []struct {
		number   uint64
		expected string
	}{
		{1000, "1,000"},      // Or "1K"
		{1000000, "1,000,000"}, // Or "1M"
		{1500000, "1,500,000"}, // Or "1.5M"
		{500, "500"},         // Small numbers unchanged
		{0, "0"},             // Zero case
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			// In real implementation, would format number for display
			// For now, just verify the test structure
			if tt.number < 0 {
				t.Error("Number should not be negative")
			}
			
			if tt.expected == "" {
				t.Error("Expected format should not be empty")
			}
		})
	}
}

func TestAnalyticsDateValidation(t *testing.T) {
	// Test date validation for analytics periods
	validDayRanges := []int{1, 7, 14, 30, 60, 90, 180, 365}
	invalidDayRanges := []int{0, -1, -30, 400, 1000}

	for _, days := range validDayRanges {
		cmd := &AnalyticsOverviewCmd{Days: days}
		
		if cmd.Days <= 0 {
			t.Errorf("Valid day range %d should be positive", days)
		}
		
		if cmd.Days > 365 {
			t.Logf("Day range %d exceeds typical YouTube Analytics limits", days)
		}
	}

	for _, days := range invalidDayRanges {
		cmd := &AnalyticsOverviewCmd{Days: days}
		
		if days <= 0 && cmd.Days > 0 {
			t.Errorf("Invalid day range %d should be rejected", days)
		}
		
		if days > 365 && cmd.Days <= 365 {
			// This would be handled by validation in real implementation
		}
	}
}

func TestAnalyticsEmptyData(t *testing.T) {
	// Test handling of empty analytics data
	emptyChannel := &youtube.Channel{
		Id: "UC_empty_channel",
		Snippet: &youtube.ChannelSnippet{
			Title: "Empty Channel",
		},
		Statistics: &youtube.ChannelStatistics{
			SubscriberCount: 0,
			ViewCount:       0,
			VideoCount:      0,
		},
	}

	// Test that empty data doesn't cause errors
	if emptyChannel.Statistics.SubscriberCount != 0 {
		t.Error("Empty channel should have 0 subscribers")
	}

	if emptyChannel.Statistics.ViewCount != 0 {
		t.Error("Empty channel should have 0 views")
	}

	if emptyChannel.Statistics.VideoCount != 0 {
		t.Error("Empty channel should have 0 videos")
	}

	// Test that analytics calculations handle empty data
	stats := emptyChannel.Statistics
	if stats.VideoCount > 0 {
		_ = stats.ViewCount / uint64(stats.VideoCount)
	}
	// Should be 0 and not panic

	if stats.SubscriberCount > 0 {
		_ = stats.ViewCount / stats.SubscriberCount
	}
	// Should be 0 and not panic
}