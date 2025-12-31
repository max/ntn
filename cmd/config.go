package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage not configuration",
	Long:  `View and modify not configuration settings.`,
}

var configGetCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get configuration value(s)",
	Long:  `Get a specific configuration value or all values if no key is provided.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			settings := viper.AllSettings()
			if len(settings) == 0 {
				fmt.Println("No configuration set. Run 'not config init' to set up.")
				return
			}
			for k, v := range settings {
				if k == "api_token" {
					v = maskToken(v.(string))
				}
				fmt.Printf("%s: %v\n", k, v)
			}
			return
		}

		key := args[0]
		value := viper.Get(key)
		if value == nil {
			fmt.Printf("Key '%s' not found\n", key)
			return
		}
		if key == "api_token" {
			value = maskToken(value.(string))
		}
		fmt.Printf("%s: %v\n", key, value)
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long:  `Set a configuration value. Common keys: api_token`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, value := args[0], args[1]
		viper.Set(key, value)
		return writeConfig()
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration interactively",
	Long:  `Set up not configuration interactively.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter your Notion API token: ")
		token, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		token = strings.TrimSpace(token)

		if token == "" {
			return fmt.Errorf("API token cannot be empty")
		}

		viper.Set("api_token", token)
		if err := writeConfig(); err != nil {
			return err
		}

		fmt.Println("Configuration saved to ~/.not.yaml")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configInitCmd)
}

func writeConfig() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := filepath.Join(home, ".not.yaml")

	settings := viper.AllSettings()
	data, err := yaml.Marshal(settings)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0600)
}

func maskToken(token string) string {
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "..." + token[len(token)-4:]
}
