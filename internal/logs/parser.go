package logs

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

type LogLevel string

const (
	LevelError   LogLevel = "ERROR"
	LevelWarn    LogLevel = "WARN"
	LevelInfo    LogLevel = "INFO"
	LevelDebug   LogLevel = "DEBUG"
	LevelTrace   LogLevel = "TRACE"
	LevelUnknown LogLevel = "UNKNOWN"
)

type LogEntry struct {
	OriginalLine string
	LineNumber   int // 1-based index from the source

	Timestamp time.Time
	Level     LogLevel
	Message   string
	IsJSON    bool

	// For multiline support
	RelatedLines []string
}

type ParseResult struct {
	Entries     []LogEntry
	StartTime   time.Time
	EndTime     time.Time
	LevelCounts map[LogLevel]int
}

// Common time layouts
var timeLayouts = []string{
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.000",
	"Jan 2 15:04:05", // Syslog
    "2006/01/02 15:04:05",
}

// Regex helpers
var (
	reLevel = regexp.MustCompile(`(?i)\b(ERROR|WARN|WARNING|INFO|DEBUG|TRACE|FATAL|CRITICAL|PANIC)\b`)
	// Simple timestamp finder: looks for patterns like 202X or Jan ...
	reTimeStart = regexp.MustCompile(`^(\d{4}[-/]\d{2}[-/]\d{2}|[A-Z][a-z]{2}\s+\d+)`)
)

func Parse(lines []string, startLineNum int) *ParseResult {
	if len(lines) == 0 {
		return &ParseResult{LevelCounts: make(map[LogLevel]int)}
	}

	entries := make([]LogEntry, 0, len(lines))
	counts := make(map[LogLevel]int)

	var currentEntry *LogEntry

	for i, line := range lines {
		lineNum := startLineNum + i
		trimmed := strings.TrimRight(line, "\r\n")
		
        if trimmed == "" {
            continue
        }

		// 1. Try JSON Parse
		if strings.HasPrefix(strings.TrimSpace(trimmed), "{") {
			entry := parseJSON(trimmed, lineNum)
			if entry != nil {
				finalizeEntry(&entries, &currentEntry, counts)
				currentEntry = entry
				continue
			}
		}

		// 2. Heuristic Parse
		isContinuation := false
        // If we have a current entry, check if this line is a continuation
		if currentEntry != nil {
			if strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "  ") {
				isContinuation = true
			} else if !reTimeStart.MatchString(trimmed) && !reLevel.MatchString(trimmed) {
                // If it doesn't have a timestamp AND doesn't have a level, likely continuation
				isContinuation = true
			}
		}

		if isContinuation && currentEntry != nil {
			currentEntry.RelatedLines = append(currentEntry.RelatedLines, trimmed)
			currentEntry.OriginalLine += "\n" + trimmed
		} else {
			// New Entry
			finalizeEntry(&entries, &currentEntry, counts)
			currentEntry = parseText(trimmed, lineNum)
		}
	}
	finalizeEntry(&entries, &currentEntry, counts)

	res := &ParseResult{
		Entries:     entries,
		LevelCounts: counts,
	}

	// Determine Time Window
	for _, e := range entries {
		if !e.Timestamp.IsZero() {
			if res.StartTime.IsZero() {
				res.StartTime = e.Timestamp
			}
			res.EndTime = e.Timestamp
		}
	}

	return res
}

func finalizeEntry(entries *[]LogEntry, current **LogEntry, counts map[LogLevel]int) {
	if *current != nil {
		counts[(*current).Level]++
		*entries = append(*entries, **current)
		*current = nil
	}
}

func parseJSON(line string, lineNum int) *LogEntry {
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return nil
	}

	entry := &LogEntry{
		OriginalLine: line,
		LineNumber:   lineNum,
		IsJSON:       true,
		Level:        LevelUnknown,
		Message:      line,
	}

	// Extract Message
	if msg, ok := raw["message"].(string); ok {
		entry.Message = msg
	} else if msg, ok := raw["msg"].(string); ok {
		entry.Message = msg
	}

	// Extract Level
	if lvl, ok := raw["level"].(string); ok {
		entry.Level = normalizeLevel(lvl)
	} else if lvl, ok := raw["severity"].(string); ok {
		entry.Level = normalizeLevel(lvl)
	}

	// Extract Time
	if ts, ok := raw["timestamp"].(string); ok {
		entry.Timestamp = parseTime(ts)
	} else if ts, ok := raw["time"].(string); ok {
		entry.Timestamp = parseTime(ts)
	}

	return entry
}

func parseText(line string, lineNum int) *LogEntry {
	entry := &LogEntry{
		OriginalLine: line,
		LineNumber:   lineNum,
		Level:        LevelUnknown,
		Message:      line,
	}

	// Extract Level
	loc := reLevel.FindStringIndex(line)
	if loc != nil {
		lvlStr := line[loc[0]:loc[1]]
		entry.Level = normalizeLevel(lvlStr)
	}

	// Extract Time
	parts := strings.SplitN(line, " ", 4)
	if len(parts) > 0 {
		t := parseTime(parts[0])
		if !t.IsZero() {
			entry.Timestamp = t
		} else if len(parts) > 1 {
			t = parseTime(parts[0] + " " + parts[1])
			if !t.IsZero() {
				entry.Timestamp = t
			}
		}
	}

	return entry
}

func normalizeLevel(lvl string) LogLevel {
	u := strings.ToUpper(lvl)
	switch {
	case strings.Contains(u, "ERR"):
		return LevelError
	case strings.Contains(u, "WARN"):
		return LevelWarn
	case strings.Contains(u, "INFO"):
		return LevelInfo
	case strings.Contains(u, "DEBUG"):
		return LevelDebug
	case strings.Contains(u, "TRACE"):
		return LevelTrace
	case strings.Contains(u, "FATAL"):
		return LevelError
    case strings.Contains(u, "PANIC"):
        return LevelError
	}
	return LevelUnknown
}

func parseTime(ts string) time.Time {
    // Clean up ts
    ts = strings.Trim(ts, "[]")
    
	for _, layout := range timeLayouts {
		t, err := time.Parse(layout, ts)
		if err == nil {
			return t
		}
	}
	return time.Time{}
}
