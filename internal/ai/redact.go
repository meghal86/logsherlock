package ai

import (
	"regexp"
    "strings"
)

var (
    // Regex for credit cards, JWTs, emails, etc.
    reEmail    = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
    reJWT      = regexp.MustCompile(`ey[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]+\.?[A-Za-z0-9-_.+/=]*`)
    reAPIKey   = regexp.MustCompile(`(?i)(api_key|apikey|secret|token|password|auth)["']?\s*[:=]\s*["']?([a-zA-Z0-9_\-]{8,})["']?`)
    reBearer   = regexp.MustCompile(`(?i)Bearer\s+[a-zA-Z0-9\-\._~\+/]+=*`)
    reAWS      = regexp.MustCompile(`(AKIA|ASIA)[0-9A-Z]{16}`)
)

// Redact replaces sensitive information in the given string with [REDACTED].
func Redact(input string) string {
    output := input
    
    output = reEmail.ReplaceAllString(output, "[EMAIL-REDACTED]")
    output = reJWT.ReplaceAllString(output, "[JWT-REDACTED]")
    output = reBearer.ReplaceAllString(output, "Bearer [TOKEN-REDACTED]")
    output = reAWS.ReplaceAllString(output, "$1[AWS-KEY-REDACTED]")
    
    // For general API keys/secrets, we need to be careful not to match too much.
    // The regex captures the key value in group 2.
    output = reAPIKey.ReplaceAllStringFunc(output, func(s string) string {
        // Find subs
        matches := reAPIKey.FindStringSubmatch(s)
        if len(matches) > 2 {
            // Replace the key part with redacted
            key := matches[2]
            return strings.Replace(s, key, "[SECRET-REDACTED]", 1)
        }
        return s
    })
    
    return output
}
