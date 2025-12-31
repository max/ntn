package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/mschoening/not/internal/client"
	"github.com/mschoening/not/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var blocksCmd = &cobra.Command{
	Use:     "blocks",
	Aliases: []string{"block"},
	Short:   "Manage Notion blocks",
	Long:    `Read and manipulate Notion blocks (page content).`,
}

var blocksGetCmd = &cobra.Command{
	Use:   "get <block-id>",
	Short: "Get a block by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		block, err := c.GetBlock(args[0])
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(block)
		}

		fmt.Printf("ID:           %s\n", block.ID)
		fmt.Printf("Type:         %s\n", block.Type)
		fmt.Printf("HasChildren:  %t\n", block.HasChildren)
		fmt.Printf("Archived:     %t\n", block.Archived)
		fmt.Printf("Created:      %s\n", block.CreatedTime)
		fmt.Printf("Updated:      %s\n", block.LastEditedTime)
		fmt.Println()
		fmt.Println(formatBlockContent(block, 0))

		return nil
	},
}

var blocksChildrenCmd = &cobra.Command{
	Use:   "children <block-id>",
	Short: "Get children of a block or page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		recursive, _ := cmd.Flags().GetBool("recursive")
		markdown, _ := cmd.Flags().GetBool("markdown")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		var blocks []models.Block
		var err error

		if recursive {
			blocks, err = c.GetBlockChildrenRecursive(args[0])
		} else {
			blocks, err = c.GetBlockChildrenAll(args[0])
		}
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(blocks)
		}

		if markdown {
			for _, block := range blocks {
				fmt.Println(blockToMarkdown(&block, 0))
			}
			return nil
		}

		for _, block := range blocks {
			fmt.Println(formatBlockContent(&block, 0))
		}

		return nil
	},
}

var blocksAppendCmd = &cobra.Command{
	Use:   "append <block-id>",
	Short: "Append content to a block or page",
	Long: `Append children blocks to a block or page.

Examples:
  # Append a paragraph
  not blocks append <page-id> --paragraph "Hello, world!"

  # Append a heading
  not blocks append <page-id> --h1 "My Heading"

  # Append a to-do
  not blocks append <page-id> --todo "Task item"

  # Append a code block
  not blocks append <page-id> --code "fmt.Println(\"hi\")" --lang go`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		paragraph, _ := cmd.Flags().GetString("paragraph")
		h1, _ := cmd.Flags().GetString("h1")
		h2, _ := cmd.Flags().GetString("h2")
		h3, _ := cmd.Flags().GetString("h3")
		bullet, _ := cmd.Flags().GetString("bullet")
		numbered, _ := cmd.Flags().GetString("numbered")
		todo, _ := cmd.Flags().GetString("todo")
		quote, _ := cmd.Flags().GetString("quote")
		code, _ := cmd.Flags().GetString("code")
		lang, _ := cmd.Flags().GetString("lang")
		divider, _ := cmd.Flags().GetBool("divider")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		var children []models.Block

		if paragraph != "" {
			children = append(children, models.NewParagraphBlock(paragraph))
		}
		if h1 != "" {
			children = append(children, models.NewHeading1Block(h1))
		}
		if h2 != "" {
			children = append(children, models.NewHeading2Block(h2))
		}
		if h3 != "" {
			children = append(children, models.NewHeading3Block(h3))
		}
		if bullet != "" {
			children = append(children, models.NewBulletedListItemBlock(bullet))
		}
		if numbered != "" {
			children = append(children, models.NewNumberedListItemBlock(numbered))
		}
		if todo != "" {
			children = append(children, models.NewToDoBlock(todo, false))
		}
		if quote != "" {
			children = append(children, models.NewQuoteBlock(quote))
		}
		if code != "" {
			if lang == "" {
				lang = "plain text"
			}
			children = append(children, models.NewCodeBlock(code, lang))
		}
		if divider {
			children = append(children, models.NewDividerBlock())
		}

		if len(children) == 0 {
			return fmt.Errorf("must specify content to append (--paragraph, --h1, --bullet, etc.)")
		}

		resp, err := c.AppendBlockChildren(args[0], children)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp.Results)
		}

		fmt.Printf("Appended %d block(s)\n", len(resp.Results))
		return nil
	},
}

var blocksDeleteCmd = &cobra.Command{
	Use:   "delete <block-id>",
	Short: "Delete a block",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		block, err := c.DeleteBlock(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Deleted block: %s\n", block.ID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(blocksCmd)
	blocksCmd.AddCommand(blocksGetCmd)
	blocksCmd.AddCommand(blocksChildrenCmd)
	blocksCmd.AddCommand(blocksAppendCmd)
	blocksCmd.AddCommand(blocksDeleteCmd)

	blocksCmd.PersistentFlags().Bool("json", false, "Output as JSON")

	blocksChildrenCmd.Flags().BoolP("recursive", "r", false, "Recursively fetch all nested children")
	blocksChildrenCmd.Flags().BoolP("markdown", "m", false, "Output as markdown")

	blocksAppendCmd.Flags().StringP("paragraph", "p", "", "Paragraph text")
	blocksAppendCmd.Flags().String("h1", "", "Heading 1 text")
	blocksAppendCmd.Flags().String("h2", "", "Heading 2 text")
	blocksAppendCmd.Flags().String("h3", "", "Heading 3 text")
	blocksAppendCmd.Flags().StringP("bullet", "b", "", "Bulleted list item")
	blocksAppendCmd.Flags().StringP("numbered", "n", "", "Numbered list item")
	blocksAppendCmd.Flags().StringP("todo", "t", "", "To-do item")
	blocksAppendCmd.Flags().StringP("quote", "q", "", "Quote text")
	blocksAppendCmd.Flags().StringP("code", "c", "", "Code content")
	blocksAppendCmd.Flags().StringP("lang", "l", "", "Code language")
	blocksAppendCmd.Flags().BoolP("divider", "d", false, "Add a divider")
}

func formatBlockContent(block *models.Block, indent int) string {
	prefix := strings.Repeat("  ", indent)

	switch block.Type {
	case "paragraph":
		if block.Paragraph != nil {
			return prefix + models.PlainText(block.Paragraph.RichText)
		}
	case "heading_1":
		if block.Heading1 != nil {
			return prefix + "# " + models.PlainText(block.Heading1.RichText)
		}
	case "heading_2":
		if block.Heading2 != nil {
			return prefix + "## " + models.PlainText(block.Heading2.RichText)
		}
	case "heading_3":
		if block.Heading3 != nil {
			return prefix + "### " + models.PlainText(block.Heading3.RichText)
		}
	case "bulleted_list_item":
		if block.BulletedListItem != nil {
			return prefix + "• " + models.PlainText(block.BulletedListItem.RichText)
		}
	case "numbered_list_item":
		if block.NumberedListItem != nil {
			return prefix + "1. " + models.PlainText(block.NumberedListItem.RichText)
		}
	case "to_do":
		if block.ToDo != nil {
			check := "[ ]"
			if block.ToDo.Checked {
				check = "[x]"
			}
			return prefix + check + " " + models.PlainText(block.ToDo.RichText)
		}
	case "toggle":
		if block.Toggle != nil {
			return prefix + "▸ " + models.PlainText(block.Toggle.RichText)
		}
	case "code":
		if block.Code != nil {
			return prefix + "```" + block.Code.Language + "\n" + prefix + models.PlainText(block.Code.RichText) + "\n" + prefix + "```"
		}
	case "quote":
		if block.Quote != nil {
			return prefix + "> " + models.PlainText(block.Quote.RichText)
		}
	case "callout":
		if block.Callout != nil {
			return prefix + "💡 " + models.PlainText(block.Callout.RichText)
		}
	case "divider":
		return prefix + "---"
	case "child_page":
		if block.ChildPage != nil {
			return prefix + "📄 " + block.ChildPage.Title
		}
	case "child_database":
		if block.ChildDatabase != nil {
			return prefix + "🗃️ " + block.ChildDatabase.Title
		}
	case "image":
		if block.Image != nil {
			url := ""
			if block.Image.External != nil {
				url = block.Image.External.URL
			} else if block.Image.File != nil {
				url = block.Image.File.URL
			}
			return prefix + "🖼️ " + url
		}
	case "bookmark":
		if block.Bookmark != nil {
			return prefix + "🔗 " + block.Bookmark.URL
		}
	case "table_of_contents":
		return prefix + "[Table of Contents]"
	}

	return prefix + "[" + block.Type + "]"
}

func blockToMarkdown(block *models.Block, indent int) string {
	prefix := strings.Repeat("  ", indent)

	switch block.Type {
	case "paragraph":
		if block.Paragraph != nil {
			return prefix + models.PlainText(block.Paragraph.RichText) + "\n"
		}
	case "heading_1":
		if block.Heading1 != nil {
			return prefix + "# " + models.PlainText(block.Heading1.RichText) + "\n"
		}
	case "heading_2":
		if block.Heading2 != nil {
			return prefix + "## " + models.PlainText(block.Heading2.RichText) + "\n"
		}
	case "heading_3":
		if block.Heading3 != nil {
			return prefix + "### " + models.PlainText(block.Heading3.RichText) + "\n"
		}
	case "bulleted_list_item":
		if block.BulletedListItem != nil {
			return prefix + "- " + models.PlainText(block.BulletedListItem.RichText) + "\n"
		}
	case "numbered_list_item":
		if block.NumberedListItem != nil {
			return prefix + "1. " + models.PlainText(block.NumberedListItem.RichText) + "\n"
		}
	case "to_do":
		if block.ToDo != nil {
			check := "[ ]"
			if block.ToDo.Checked {
				check = "[x]"
			}
			return prefix + "- " + check + " " + models.PlainText(block.ToDo.RichText) + "\n"
		}
	case "code":
		if block.Code != nil {
			return prefix + "```" + block.Code.Language + "\n" + models.PlainText(block.Code.RichText) + "\n```\n"
		}
	case "quote":
		if block.Quote != nil {
			return prefix + "> " + models.PlainText(block.Quote.RichText) + "\n"
		}
	case "divider":
		return prefix + "---\n"
	case "image":
		if block.Image != nil {
			url := ""
			if block.Image.External != nil {
				url = block.Image.External.URL
			} else if block.Image.File != nil {
				url = block.Image.File.URL
			}
			caption := ""
			if len(block.Image.Caption) > 0 {
				caption = models.PlainText(block.Image.Caption)
			}
			return prefix + fmt.Sprintf("![%s](%s)\n", caption, url)
		}
	case "bookmark":
		if block.Bookmark != nil {
			return prefix + fmt.Sprintf("<%s>\n", block.Bookmark.URL)
		}
	}

	return ""
}
