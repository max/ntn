package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/mschoening/ntn/internal/client"
	"github.com/mschoening/ntn/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var dbCmd = &cobra.Command{
	Use:     "db",
	Aliases: []string{"database", "databases"},
	Short:   "Manage Notion databases",
	Long:    `Query and manage Notion databases.`,
}

var dbListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all databases",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		resp, err := c.SearchDatabases("", limit)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp.Results)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tTITLE")

		for _, raw := range resp.Results {
			var db models.Database
			if err := json.Unmarshal(raw, &db); err != nil {
				continue
			}
			fmt.Fprintf(w, "%s\t%s\n", db.ID, db.GetTitle())
		}
		return w.Flush()
	},
}

var dbGetCmd = &cobra.Command{
	Use:   "get <database-id>",
	Short: "Get database schema",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		db, err := c.GetDatabase(args[0])
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(db)
		}

		fmt.Printf("ID:          %s\n", db.ID)
		fmt.Printf("Title:       %s\n", db.GetTitle())
		fmt.Printf("Description: %s\n", db.GetDescription())
		fmt.Printf("URL:         %s\n", db.URL)
		fmt.Printf("Created:     %s\n", db.CreatedTime)
		fmt.Printf("Updated:     %s\n", db.LastEditedTime)
		fmt.Printf("Inline:      %t\n", db.IsInline)

		fmt.Println("\nProperties:")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  NAME\tTYPE\tID")
		for name, prop := range db.Properties {
			fmt.Fprintf(w, "  %s\t%s\t%s\n", name, prop.Type, prop.ID)
		}
		return w.Flush()
	},
}

var dbQueryCmd = &cobra.Command{
	Use:   "query <database-id>",
	Short: "Query a database",
	Long: `Query a database with optional filters and sorting.

Examples:
  # Query all entries
  ntn db query <database-id>

  # Query with JSON filter
  ntn db query <database-id> --filter '{"property":"Status","select":{"equals":"Done"}}'

  # Sort by a property
  ntn db query <database-id> --sort "Created" --order desc`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		filterJSON, _ := cmd.Flags().GetString("filter")
		sortProp, _ := cmd.Flags().GetString("sort")
		order, _ := cmd.Flags().GetString("order")
		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		req := &models.DatabaseQueryRequest{
			PageSize: limit,
		}

		if filterJSON != "" {
			var filter models.Filter
			if err := json.Unmarshal([]byte(filterJSON), &filter); err != nil {
				return fmt.Errorf("invalid filter JSON: %w", err)
			}
			req.Filter = &filter
		}

		if sortProp != "" {
			direction := "descending"
			if order == "asc" {
				direction = "ascending"
			}

			// Check if sorting by timestamp
			if sortProp == "created_time" || sortProp == "last_edited_time" {
				req.Sorts = []models.Sort{{
					Timestamp: sortProp,
					Direction: direction,
				}}
			} else {
				req.Sorts = []models.Sort{{
					Property:  sortProp,
					Direction: direction,
				}}
			}
		}

		resp, err := c.QueryDatabase(args[0], req)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp.Results)
		}

		if len(resp.Results) == 0 {
			fmt.Println("No results found")
			return nil
		}

		// Build header from first result's properties
		var propNames []string
		for name, prop := range resp.Results[0].Properties {
			if prop.Type == "title" {
				propNames = append([]string{name}, propNames...) // Title first
			} else {
				propNames = append(propNames, name)
			}
		}

		// Limit columns for readability
		maxCols := 5
		if len(propNames) > maxCols {
			propNames = propNames[:maxCols]
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, strings.Join(propNames, "\t"))

		for _, page := range resp.Results {
			var vals []string
			for _, name := range propNames {
				prop := page.Properties[name]
				val := formatPropertyValue(&prop)
				// Truncate long values
				if len(val) > 40 {
					val = val[:37] + "..."
				}
				vals = append(vals, val)
			}
			fmt.Fprintln(w, strings.Join(vals, "\t"))
		}
		w.Flush()

		if resp.HasMore {
			fmt.Printf("\n(showing %d results, more available)\n", len(resp.Results))
		}

		return nil
	},
}

var dbAddCmd = &cobra.Command{
	Use:   "add <database-id>",
	Short: "Add a row to a database",
	Long: `Add a new row (page) to a database.

Examples:
  # Add with title only
  ntn db add <database-id> --title "New Item"

  # Add with properties as JSON
  ntn db add <database-id> --props '{"Name":{"title":[{"text":{"content":"Item"}}]}}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		title, _ := cmd.Flags().GetString("title")
		propsJSON, _ := cmd.Flags().GetString("props")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		req := &models.PageCreateRequest{
			Parent:     models.NewDatabaseParent(args[0]),
			Properties: make(map[string]models.Property),
		}

		if propsJSON != "" {
			if err := json.Unmarshal([]byte(propsJSON), &req.Properties); err != nil {
				return fmt.Errorf("invalid props JSON: %w", err)
			}
		} else if title != "" {
			// Try common title property names
			req.Properties["Name"] = models.NewTitleProperty(title)
		} else {
			return fmt.Errorf("must specify --title or --props")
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

		fmt.Printf("Created: %s\n", page.ID)
		fmt.Printf("URL: %s\n", page.URL)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(dbCmd)
	dbCmd.AddCommand(dbListCmd)
	dbCmd.AddCommand(dbGetCmd)
	dbCmd.AddCommand(dbQueryCmd)
	dbCmd.AddCommand(dbAddCmd)

	dbCmd.PersistentFlags().Bool("json", false, "Output as JSON")

	dbListCmd.Flags().IntP("limit", "l", 50, "Maximum number of results")

	dbQueryCmd.Flags().StringP("filter", "f", "", "Filter as JSON")
	dbQueryCmd.Flags().StringP("sort", "s", "", "Property to sort by")
	dbQueryCmd.Flags().StringP("order", "o", "desc", "Sort order: asc or desc")
	dbQueryCmd.Flags().IntP("limit", "l", 50, "Maximum number of results")

	dbAddCmd.Flags().String("title", "", "Title for the new row")
	dbAddCmd.Flags().String("props", "", "Properties as JSON")
}
