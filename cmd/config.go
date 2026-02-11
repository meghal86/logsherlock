package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Generate default config file",
	Run: func(cmd *cobra.Command, args []string) {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		path := home + "/.logsherlock"
		if err := os.MkdirAll(path, 0755); err != nil {
			fmt.Println("Error creating directory:", err)
			return
		}
		file := path + "/config.yaml"
		
		// Check exists
		if _, err := os.Stat(file); err == nil {
			fmt.Println("Config file already exists at", file)
			return
		}

		defaultConfig := map[string]interface{}{
			"api_key":   "",
			"base_url":  "https://api.openai.com/v1",
			"model":     "gpt-4o-mini",
			"max_lines": 1000,
			"redact":    true, // default to true in yaml
			"theme":     "detective",
		}

		data, _ := yaml.Marshal(defaultConfig)
		if err := os.WriteFile(file, data, 0644); err != nil {
			fmt.Println("Error writing config:", err)
			return
		}
		fmt.Println("Initialized config at", file)
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show effective configuration",
	Run: func(cmd *cobra.Command, args []string) {
		// Mask API Key
		settings := viper.AllSettings()
		if key, ok := settings["api_key"].(string); ok && key != "" {
			if len(key) > 4 {
				settings["api_key"] = key[:4] + "****"
			} else {
				settings["api_key"] = "****"
			}
		}

		// Print as YAML
		data, _ := yaml.Marshal(settings)
		fmt.Println(string(data))
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
}
