package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"google.golang.org/api/youtube/v3"
)

type CommentCmd struct {
	List    CommentListCmd    `kong:"cmd,help='List comments for a video'"`
	Post    CommentPostCmd    `kong:"cmd,help='Post a top-level comment on a video'"`
	Reply   CommentReplyCmd   `kong:"cmd,help='Reply to a comment'"`
	Update  CommentUpdateCmd  `kong:"cmd,help='Update/edit a comment'"`
	Delete  CommentDeleteCmd  `kong:"cmd,help='Delete a comment'"`
}

type CommentListCmd struct {
	VideoID string `kong:"arg,help='Video ID'"`
	Max     int    `kong:"help='Maximum number of comments to list',default=20"`
	OutputFormat
}

type CommentReplyCmd struct {
	ParentCommentID string `kong:"arg,help='Parent comment ID'"`
	ReplyText       string `kong:"arg,help='Reply text'"`
	OutputFormat
}

type CommentPostCmd struct {
	VideoID string `kong:"arg,help='Video ID to comment on'"`
	Text    string `kong:"arg,help='Comment text'"`
	OutputFormat
}

type CommentUpdateCmd struct {
	CommentID string `kong:"arg,help='Comment ID to update'"`
	Text      string `kong:"arg,help='New comment text'"`
	OutputFormat
}

type CommentDeleteCmd struct {
	CommentID string `kong:"arg,help='Comment ID to delete'"`
}

func (cmd *CommentListCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	commentsCall := service.CommentThreads.List([]string{"snippet", "replies"}).
		VideoId(cmd.VideoID).
		MaxResults(int64(cmd.Max)).
		Order("relevance")

	commentsResp, err := commentsCall.Do()
	if err != nil {
		return fmt.Errorf("failed to list comments: %v", err)
	}

	if cmd.JSON {
		return cmd.FormatOutput(commentsResp.Items)
	}

	if len(commentsResp.Items) == 0 {
		fmt.Printf("No comments found for video: %s\n", cmd.VideoID)
		return nil
	}

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Comment ID", "Author", "Text", "Likes", "Published"})
	table.SetAutoWrapText(false)
	table.SetRowLine(true)

	for _, thread := range commentsResp.Items {
		topComment := thread.Snippet.TopLevelComment
		snippet := topComment.Snippet

		// Parse published date
		published, _ := time.Parse(time.RFC3339, snippet.PublishedAt)
		publishedStr := published.Format("2006-01-02 15:04")

		// Truncate text if too long
		text := snippet.TextDisplay
		if len(text) > 100 {
			text = text[:97] + "..."
		}
		// Replace line breaks with spaces for table display
		text = strings.ReplaceAll(text, "\n", " ")
		text = strings.ReplaceAll(text, "\r", " ")

		table.Append([]string{
			topComment.Id,
			snippet.AuthorDisplayName,
			text,
			fmt.Sprintf("%d", snippet.LikeCount),
			publishedStr,
		})

		// Add replies if any
		if thread.Replies != nil && len(thread.Replies.Comments) > 0 {
			for _, reply := range thread.Replies.Comments {
				replySnippet := reply.Snippet
				replyPublished, _ := time.Parse(time.RFC3339, replySnippet.PublishedAt)
				replyPublishedStr := replyPublished.Format("2006-01-02 15:04")

				replyText := replySnippet.TextDisplay
				if len(replyText) > 80 {
					replyText = replyText[:77] + "..."
				}
				replyText = strings.ReplaceAll(replyText, "\n", " ")
				replyText = strings.ReplaceAll(replyText, "\r", " ")

				table.Append([]string{
					"  ↳ " + reply.Id,
					replySnippet.AuthorDisplayName,
					replyText,
					fmt.Sprintf("%d", replySnippet.LikeCount),
					replyPublishedStr,
				})
			}
		}
	}

	table.Render()
	return nil
}

func (cmd *CommentReplyCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Create reply comment
	comment := &youtube.Comment{
		Snippet: &youtube.CommentSnippet{
			ParentId:  cmd.ParentCommentID,
			TextOriginal: cmd.ReplyText,
		},
	}

	fmt.Printf("Posting reply to comment: %s\n", cmd.ParentCommentID)
	fmt.Printf("Reply text: %s\n", cmd.ReplyText)

	commentResponse, err := service.Comments.Insert([]string{"snippet"}, comment).Do()
	if err != nil {
		return fmt.Errorf("failed to post reply: %v", err)
	}

	fmt.Printf("✅ Reply posted successfully!\n")
	fmt.Printf("Comment ID: %s\n", commentResponse.Id)

	if cmd.JSON {
		return cmd.FormatOutput(commentResponse)
	}

	return nil
}

func (cmd *CommentPostCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Create comment thread (top-level comment)
	commentThread := &youtube.CommentThread{
		Snippet: &youtube.CommentThreadSnippet{
			VideoId: cmd.VideoID,
			TopLevelComment: &youtube.Comment{
				Snippet: &youtube.CommentSnippet{
					TextOriginal: cmd.Text,
				},
			},
		},
	}

	fmt.Printf("Posting comment on video: %s\n", cmd.VideoID)
	fmt.Printf("Comment text: %s\n", cmd.Text)

	threadResponse, err := service.CommentThreads.Insert([]string{"snippet"}, commentThread).Do()
	if err != nil {
		return fmt.Errorf("failed to post comment: %v", err)
	}

	fmt.Printf("✅ Comment posted successfully!\n")
	fmt.Printf("Comment ID: %s\n", threadResponse.Snippet.TopLevelComment.Id)

	if cmd.JSON {
		return cmd.FormatOutput(threadResponse.Snippet.TopLevelComment)
	}

	return nil
}

func (cmd *CommentUpdateCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get existing comment info
	commentCall := service.Comments.List([]string{"snippet"}).Id(cmd.CommentID)
	commentResp, err := commentCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get comment info: %v", err)
	}

	if len(commentResp.Items) == 0 {
		return fmt.Errorf("comment not found: %s", cmd.CommentID)
	}

	existing := commentResp.Items[0]

	// Create updated comment
	comment := &youtube.Comment{
		Id: cmd.CommentID,
		Snippet: &youtube.CommentSnippet{
			TextOriginal: cmd.Text,
		},
	}

	fmt.Printf("Updating comment: %s\n", cmd.CommentID)
	fmt.Printf("Old text: %s\n", existing.Snippet.TextOriginal)
	fmt.Printf("New text: %s\n", cmd.Text)

	commentResponse, err := service.Comments.Update([]string{"snippet"}, comment).Do()
	if err != nil {
		return fmt.Errorf("failed to update comment: %v", err)
	}

	fmt.Printf("✅ Comment updated successfully!\n")
	fmt.Printf("Comment ID: %s\n", commentResponse.Id)

	if cmd.JSON {
		return cmd.FormatOutput(commentResponse)
	}

	return nil
}

func (cmd *CommentDeleteCmd) Run(ctx *Context) error {
	service, err := getYouTubeService(ctx)
	if err != nil {
		return err
	}

	// Get comment details first to show what we're deleting
	commentCall := service.Comments.List([]string{"snippet"}).Id(cmd.CommentID)
	commentResp, err := commentCall.Do()
	if err != nil {
		return fmt.Errorf("failed to get comment details: %v", err)
	}

	if len(commentResp.Items) == 0 {
		return fmt.Errorf("comment not found: %s", cmd.CommentID)
	}

	comment := commentResp.Items[0]
	snippet := comment.Snippet

	// Show comment details
	fmt.Printf("Comment to delete:\n")
	fmt.Printf("Author: %s\n", snippet.AuthorDisplayName)
	fmt.Printf("Text: %s\n", snippet.TextDisplay)
	fmt.Printf("Published: %s\n", snippet.PublishedAt)

	// Confirm deletion
	fmt.Printf("\nAre you sure you want to delete this comment? (y/N): ")
	var response string
	_, err = fmt.Scanln(&response)
	if err != nil || (strings.ToLower(response) != "y" && strings.ToLower(response) != "yes") {
		fmt.Println("Deletion cancelled")
		return nil
	}

	deleteCall := service.Comments.Delete(cmd.CommentID)
	err = deleteCall.Do()
	if err != nil {
		return fmt.Errorf("failed to delete comment: %v", err)
	}

	fmt.Printf("✅ Comment %s deleted successfully\n", cmd.CommentID)
	return nil
}

// truncateText function is defined in channel.go