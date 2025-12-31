package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mschoening/not/internal/client"
	"github.com/mschoening/not/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var pagesCmd = &cobra.Command{
	Use:   "pages",
	Short: "Manage Notion pages",
	Long:  `Create, read, update, and archive Notion pages.`,
}

var pagesGetCmd = &cobra.Command{
	Use:   "get <page-id>",
	Short: "Get a page by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		page, err := c.GetPage(args[0])
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(page)
		}

		fmt.Printf("ID:      %s\n", page.ID)
		fmt.Printf("Title:   %s\n", page.Title())
		fmt.Printf("URL:     %s\n", page.URL)
		fmt.Printf("Created: %s\n", page.CreatedTime)
		fmt.Printf("Updated: %s\n", page.LastEditedTime)
		fmt.Printf("Archived: %t\n", page.Archived)

		if len(page.Properties) > 0 {
			fmt.Println("\nProperties:")
			for name, prop := range page.Properties {
				val := formatPropertyValue(&prop)
				fmt.Printf("  %s: %s\n", name, val)
			}
		}

		return nil
	},
}

var pagesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new page",
	Long: `Create a new page in Notion.

Examples:
  # Create a page under another page
  not pages create --parent-page <page-id> --title "My New Page"

  # Create a page in a database
  not pages create --parent-db <database-id> --title "New Entry"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		parentPage, _ := cmd.Flags().GetString("parent-page")
		parentDB, _ := cmd.Flags().GetString("parent-db")
		title, _ := cmd.Flags().GetString("title")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		if parentPage == "" && parentDB == "" {
			return fmt.Errorf("must specify --parent-page or --parent-db")
		}

		req := &models.PageCreateRequest{
			Properties: make(map[string]models.Property),
		}

		if parentPage != "" {
			req.Parent = models.NewPageParent(parentPage)
			req.Properties["title"] = models.NewTitleProperty(title)
		} else {
			req.Parent = models.NewDatabaseParent(parentDB)
			// For database pages, the title property might have a different name
			// Default to "Name" or "Title" which are common
			req.Properties["Name"] = models.NewTitleProperty(title)
		}

		page, err := c.CreatePage(req)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(page)
		}

		fmt.Printf("Created page: %s\n", page.ID)
		fmt.Printf("URL: %s\n", page.URL)
		return nil
	},
}

var pagesUpdateCmd = &cobra.Command{
	Use:   "update <page-id>",
	Short: "Update a page",
	Long: `Update a page's properties.

Examples:
  # Update title
  not pages update <page-id> --title "New Title"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		title, _ := cmd.Flags().GetString("title")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		req := &models.PageUpdateRequest{
			Properties: make(map[string]models.Property),
		}

		if title != "" {
			req.Properties["title"] = models.NewTitleProperty(title)
		}

		page, err := c.UpdatePage(args[0], req)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(page)
		}

		fmt.Printf("Updated page: %s\n", page.ID)
		return nil
	},
}

var pagesArchiveCmd = &cobra.Command{
	Use:   "archive <page-id>",
	Short: "Archive a page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		page, err := c.ArchivePage(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Archived page: %s\n", page.ID)
		return nil
	},
}

var pagesRestoreCmd = &cobra.Command{
	Use:   "restore <page-id>",
	Short: "Restore an archived page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		page, err := c.RestorePage(args[0])
		if err != nil {
			return err
		}

		fmt.Printf("Restored page: %s\n", page.ID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pagesCmd)
	pagesCmd.AddCommand(pagesGetCmd)
	pagesCmd.AddCommand(pagesCreateCmd)
	pagesCmd.AddCommand(pagesUpdateCmd)
	pagesCmd.AddCommand(pagesArchiveCmd)
	pagesCmd.AddCommand(pagesRestoreCmd)

	pagesCmd.PersistentFlags().Bool("json", false, "Output as JSON")

	pagesCreateCmd.Flags().String("parent-page", "", "Parent page ID")
	pagesCreateCmd.Flags().String("parent-db", "", "Parent database ID")
	pagesCreateCmd.Flags().String("title", "", "Page title")

	pagesUpdateCmd.Flags().String("title", "", "New page title")
}

func formatPropertyValue(prop *models.Property) string {
	switch prop.Type {
	case "title":
		return models.PlainText(prop.Title)
	case "rich_text":
		return models.PlainText(prop.RichText)
	case "number":
		if prop.Number != nil {
			return fmt.Sprintf("%v", *prop.Number)
		}
	case "select":
		if prop.Select != nil {
			return prop.Select.Name
		}
	case "multi_select":
		var names []string
		for _, opt := range prop.MultiSelect {
			names = append(names, opt.Name)
		}
		return fmt.Sprintf("%v", names)
	case "status":
		if prop.Status != nil {
			return prop.Status.Name
		}
	case "date":
		if prop.Date != nil {
			if prop.Date.End != nil {
				return fmt.Sprintf("%s → %s", prop.Date.Start, *prop.Date.End)
			}
			return prop.Date.Start
		}
	case "checkbox":
		if prop.Checkbox != nil {
			return fmt.Sprintf("%t", *prop.Checkbox)
		}
	case "url":
		if prop.URL != nil {
			return *prop.URL
		}
	case "email":
		if prop.Email != nil {
			return *prop.Email
		}
	case "phone_number":
		if prop.PhoneNumber != nil {
			return *prop.PhoneNumber
		}
	case "created_time":
		if prop.CreatedTime != nil {
			return *prop.CreatedTime
		}
	case "last_edited_time":
		if prop.LastEditedTime != nil {
			return *prop.LastEditedTime
		}
	case "created_by":
		if prop.CreatedBy != nil {
			return prop.CreatedBy.Name
		}
	case "last_edited_by":
		if prop.LastEditedBy != nil {
			return prop.LastEditedBy.Name
		}
	case "relation":
		var ids []string
		for _, rel := range prop.Relation {
			ids = append(ids, rel.ID)
		}
		return fmt.Sprintf("%v", ids)
	case "formula":
		if prop.Formula != nil {
			switch prop.Formula.Type {
			case "string":
				if prop.Formula.String != nil {
					return *prop.Formula.String
				}
			case "number":
				if prop.Formula.Number != nil {
					return fmt.Sprintf("%v", *prop.Formula.Number)
				}
			case "boolean":
				if prop.Formula.Boolean != nil {
					return fmt.Sprintf("%t", *prop.Formula.Boolean)
				}
			}
		}
	}
	return fmt.Sprintf("(%s)", prop.Type)
}
