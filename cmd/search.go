package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mschoening/not/internal/client"
	"github.com/mschoening/not/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search pages and databases",
	Long:  `Search for pages and databases in your Notion workspace by title.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		query := ""
		if len(args) > 0 {
			query = args[0]
		}

		filterType, _ := cmd.Flags().GetString("filter")
		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		req := &models.SearchRequest{
			Query:    query,
			PageSize: limit,
		}

		if filterType == "page" {
			req.Filter = models.NewPageFilter()
		} else if filterType == "database" {
			req.Filter = models.NewDatabaseFilter()
		}

		resp, err := c.Search(req)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp.Results)
		}

		// Parse results to get type and title
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "TYPE\tID\tTITLE")

		for _, raw := range resp.Results {
			var base struct {
				Object string `json:"object"`
				ID     string `json:"id"`
			}
			if err := json.Unmarshal(raw, &base); err != nil {
				continue
			}

			title := ""
			if base.Object == "page" {
				var page models.Page
				if err := json.Unmarshal(raw, &page); err == nil {
					title = page.Title()
				}
			} else if base.Object == "database" {
				var db models.Database
				if err := json.Unmarshal(raw, &db); err == nil {
					title = db.GetTitle()
				}
			}

			fmt.Fprintf(w, "%s\t%s\t%s\n", base.Object, base.ID, title)
		}
		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringP("filter", "f", "", "Filter by type: page, database")
	searchCmd.Flags().IntP("limit", "l", 20, "Maximum number of results")
	searchCmd.Flags().Bool("json", false, "Output as JSON")
}
