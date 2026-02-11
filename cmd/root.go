package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "logsherlock",
	Short: "Sherlock Holmes for your logs",
	Long: `AI-powered incident investigation that shows its evidence.
Designed for SREs to investigate incidents directly from the CLI.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.logsherlock/config.yaml)")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable color output")
	rootCmd.PersistentFlags().String("format", "text", "Output format (text|md|json)")
	rootCmd.PersistentFlags().String("out", "", "Write output to file instead of stdout")
	rootCmd.PersistentFlags().Int("max-lines", 1000, "Max lines to read from end of file")
	rootCmd.PersistentFlags().String("model", "gpt-4o-mini", "AI model to use")
	rootCmd.PersistentFlags().String("redact", "on", "Redaction mode (on|off)") // logic handled in analyze
    
    // Bind flags to viper
    viper.BindPFlag("max_lines", rootCmd.PersistentFlags().Lookup("max-lines"))
    viper.BindPFlag("model", rootCmd.PersistentFlags().Lookup("model"))
    viper.BindPFlag("redact", rootCmd.PersistentFlags().Lookup("redact"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home + "/.logsherlock")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.SetEnvPrefix("LOGSHERLOCK")
	viper.AutomaticEnv() 

    // Set defaults
    viper.SetDefault("base_url", "https://api.openai.com/v1")
    viper.SetDefault("model", "gpt-4o-mini")
    viper.SetDefault("max_lines", 1000)
    viper.SetDefault("redact", true)

	if err := viper.ReadInConfig(); err == nil {
		// fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
