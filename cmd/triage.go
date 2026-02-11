package cmd

import (
    "fmt"
    "os"
    "sort"
    "time"

    "github.com/meghal86/logsherlock/internal/logs"
    "github.com/meghal86/logsherlock/internal/report"
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var triageCmd = &cobra.Command{
    Use:   "triage [file|-]",
    Short: "Fast, local log snapshot (No AI)",
    Long:  `Quickly parses logs to show error counts, top messages, and a timeline snapshot.`,
    Args:  cobra.MaximumNArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        filename := "-"
        if len(args) > 0 {
            filename = args[0]
        }

        maxLines := viper.GetInt("max_lines")
        lines, err := logs.ReadLastLines(filename, maxLines)
        if err != nil {
            fmt.Printf("Error reading logs: %v\n", err)
            os.Exit(2)
        }
        
        // Parse
        res := logs.Parse(lines, 1) // Start line 1 relative
        
        // Aggregate Data for Report
        data := report.TriageData{
            Source:      filename,
            LineCount:   len(lines),
            LevelCounts: res.LevelCounts,
            TimeStart:   "Unknown",
            TimeEnd:     "Unknown",
        }
        
        if !res.StartTime.IsZero() {
            data.TimeStart = res.StartTime.Format(time.RFC3339)
            data.TimeEnd = res.EndTime.Format(time.RFC3339)
        }
        
        // Top Errors / Messages
        // We need to count specific messages.
        msgCounts := make(map[string]int)
        for _, e := range res.Entries {
            if e.Level == logs.LevelError || e.Level == logs.LevelWarn || e.Level == logs.LevelUnknown {
                 // Simple clustering: truncate message or use first N chars?
                 // Or exact match. Let's use exact match of the first line of message.
                 msg := e.Message
                 if len(msg) > 100 { msg = msg[:100] + "..." }
                 msgCounts[msg]++
            }
        }
        
        // Sort
        type kv struct {
            Key   string
            Value int
        }
        var ss []kv
        for k, v := range msgCounts {
            ss = append(ss, kv{k, v})
        }
        sort.Slice(ss, func(i, j int) bool {
            return ss[i].Value > ss[j].Value
        })
        
        for i := 0; i < 5 && i < len(ss); i++ {
             data.TopErrors = append(data.TopErrors, fmt.Sprintf("\"%s\" (%d)", ss[i].Key, ss[i].Value))
        }

        // Critical Events (Last 5 errors)
        count := 0
        for i := len(res.Entries) - 1; i >= 0; i-- {
            e := res.Entries[i]
            if e.Level == logs.LevelError || e.Level == logs.LevelUnknown { // Unknown might be bad
                // But only if it looks critical.
                if e.Level == logs.LevelError {
                    ts := e.Timestamp.Format("15:04:05")
                    if ts == "0001-01-01 00:00:00" { ts = "?" }
                    data.CriticalEvents = append(data.CriticalEvents, fmt.Sprintf("%s ERROR: %s", ts, e.Message))
                    count++
                    if count >= 5 { break }
                }
            }
        }

        format, _ := cmd.Flags().GetString("format")
        outPath, _ := cmd.Flags().GetString("out")
        
        if err := report.RenderTriage(data, format, outPath); err != nil {
            fmt.Printf("Error rendering report: %v\n", err)
            os.Exit(1)
        }
    },
}

func init() {
    rootCmd.AddCommand(triageCmd)
}
