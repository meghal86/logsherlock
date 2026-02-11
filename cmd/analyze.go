package cmd

import (
	"fmt"
	"os"

	"github.com/meghal86/logsherlock/internal/ai"
	"github.com/meghal86/logsherlock/internal/logs"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze [file|-]",
	Short: "AI-powered investigation",
	Long:  `Reads the last N lines of logs and uses AI to generate a detective-style investigation report.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filename := "-"
		if len(args) > 0 {
			filename = args[0]
		}

		apiKey := viper.GetString("api_key")
		if apiKey == "" {
			fmt.Println("Error: AI mode requires LOGSHERLOCK_API_KEY.")
			fmt.Println("Run `logsherlock triage` for non-AI analysis.")
			os.Exit(3)
		}

		maxLines := viper.GetInt("max_lines")
		lines, err := logs.ReadLastLines(filename, maxLines)
		if err != nil {
			fmt.Printf("Error reading logs: %v\n", err)
			os.Exit(2)
		}

		// Redaction
		shouldRedact := viper.GetBool("redact")
		var processedLogs string
		if shouldRedact {
			// Redact each line? Or join then redact?
			// Join then redact might be faster but line numbering is tricky if redaction changes length drastically?
			// Redaction shouldn't change line count.
			// Let's join first, then redact.
            // Wait, we need line numbers for evidence.
            
            // Actually, let's format the logs with line numbers BEFORE sending to AI.
            // "Evidence - [line X]"
            
            var sb string
            for i, line := range lines {
                // Line numbers are 1-based relative to the chunk?
                // Or absolute if possible? readLastLines doesn't give absolute start.
                // Let's assume relative 1..N for the snippet.
                lineNum := i + 1
                sb += fmt.Sprintf("[line %d] %s\n", lineNum, line)
            }
            
            processedLogs = ai.Redact(sb)
		} else {
             var sb string
             for i, line := range lines {
                lineNum := i + 1
                sb += fmt.Sprintf("[line %d] %s\n", lineNum, line)
             }
             processedLogs = sb
        }

		client := ai.NewClient(ai.Config{
			APIKey:  apiKey,
			BaseURL: viper.GetString("base_url"),
			Model:   viper.GetString("model"),
		})

		fmt.Println("🔍 Analyzing logs with AI... (this may take a moment)")
		report, err := client.Analyze(ai.AnalysisRequest{
			Logs:     processedLogs,
			LogCount: len(lines),
            Redacted: shouldRedact,
		})
		if err != nil {
			fmt.Printf("AI Analysis failed: %v\n", err)
			os.Exit(4)
		}

        outPath, _ := cmd.Flags().GetString("out")
        if outPath != "" {
            os.WriteFile(outPath, []byte(report), 0644)
        } else {
		    fmt.Println(report)
        }
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
}
