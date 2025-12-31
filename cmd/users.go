package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mschoening/not/internal/client"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var usersCmd = &cobra.Command{
	Use:   "users",
	Short: "Manage workspace users",
	Long:  `List and retrieve information about users in your Notion workspace.`,
}

var usersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users in the workspace",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		resp, err := c.ListUsers()
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp.Results)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tTYPE\tEMAIL")
		for _, user := range resp.Results {
			email := ""
			if user.Person != nil {
				email = user.Person.Email
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", user.ID, user.Name, user.Type, email)
		}
		return w.Flush()
	},
}

var usersGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a user by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		user, err := c.GetUser(args[0])
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(user)
		}

		fmt.Printf("ID:   %s\n", user.ID)
		fmt.Printf("Name: %s\n", user.Name)
		fmt.Printf("Type: %s\n", user.Type)
		if user.Person != nil {
			fmt.Printf("Email: %s\n", user.Person.Email)
		}
		if user.AvatarURL != nil {
			fmt.Printf("Avatar: %s\n", *user.AvatarURL)
		}
		return nil
	},
}

var usersMeCmd = &cobra.Command{
	Use:   "me",
	Short: "Get the current bot user",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(viper.GetString("api_token"))

		user, err := c.GetMe()
		if err != nil {
			return err
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(user)
		}

		fmt.Printf("ID:   %s\n", user.ID)
		fmt.Printf("Name: %s\n", user.Name)
		fmt.Printf("Type: %s\n", user.Type)
		if user.Bot != nil {
			fmt.Printf("Workspace: %s\n", user.Bot.WorkspaceName)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(usersCmd)
	usersCmd.AddCommand(usersListCmd)
	usersCmd.AddCommand(usersGetCmd)
	usersCmd.AddCommand(usersMeCmd)

	usersCmd.PersistentFlags().Bool("json", false, "Output as JSON")
}
