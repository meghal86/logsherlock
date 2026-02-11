package report

import (
    "encoding/json"
    "fmt"
    "os"
    
    "github.com/fatih/color"
    "github.com/meghal86/logsherlock/internal/logs"
)

type TriageData struct {
    Source        string
    LineCount     int
    TimeStart     string
    TimeEnd       string
    LevelCounts   map[logs.LogLevel]int
    TopErrors     []string
    CriticalEvents []string
}

func RenderTriage(data TriageData, format string, outPath string) error {
    var output string
    
    switch format {
    case "json":
        b, _ := json.MarshalIndent(data, "", "  ")
        output = string(b)
    case "md":
        output = fmt.Sprintf("# 🔍 LOGSHERLOCK TRIAGE SNAPSHOT\n\n"+
            "**Source:** %s\n"+
            "**Lines Analyzed:** %d\n"+
            "**Time Window:** %s → %s\n\n"+
            "## Top Levels\n", data.Source, data.LineCount, data.TimeStart, data.TimeEnd)
        for k, v := range data.LevelCounts {
            output += fmt.Sprintf("- **%s:** %d\n", k, v)
        }
        // Add more MD formatting...
    default: // text
        // Headers
        bold := color.New(color.Bold).SprintFunc()
        cyan := color.New(color.FgCyan).SprintFunc()
        red := color.New(color.FgRed).SprintFunc()
        yellow := color.New(color.FgYellow).SprintFunc()

        output = fmt.Sprintf("%s\n\n", bold("🔍 LOGSHERLOCK TRIAGE SNAPSHOT"))
        output += fmt.Sprintf("Source: %s\n", data.Source)
        output += fmt.Sprintf("Lines analyzed: %d\n", data.LineCount)
        output += fmt.Sprintf("Time window: %s → %s\n\n", data.TimeStart, data.TimeEnd)

        output += bold("Top levels:\n")
        
        // Use consistent formatting
        printLevel := func(l logs.LogLevel, c int) string {
            s := fmt.Sprintf("- %s: %d", l, c)
            switch l {
            case logs.LevelError: return red(s)
            case logs.LevelWarn: return yellow(s)
            case logs.LevelInfo: return cyan(s)
            default: return s
            }
        }
        
        for k, v := range data.LevelCounts {
            if v > 0 {
                output += printLevel(k, v) + "\n"
            }
        }
        
        output += fmt.Sprintf("\n%s\n", bold("Recent critical events:"))
        for _, e := range data.CriticalEvents {
             output += fmt.Sprintf("- %s\n", e)
        }
        
        output += fmt.Sprintf("\n%s\n- Run: logsherlock analyze %s\n", bold("Hint:"), data.Source)
    }

    if outPath != "" {
        return os.WriteFile(outPath, []byte(output), 0644)
    }
    fmt.Println(output)
    return nil
}
