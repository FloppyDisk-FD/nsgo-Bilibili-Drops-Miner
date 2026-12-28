// Package bili implements the Bilibili live drops HTTP client, WBI signing,
// x25Kn heartbeat protocol, task progress/discovery, mission rewards, and QR login.
package bili

import (
	"fmt"
	"net/http"
	"regexp"
)

// sensitiveParamRe redacts credential-bearing query/cookie/URL parameters.
var sensitiveParamRe = regexp.MustCompile(
	`(?i)\b(csrf_token|csrf|bili_jct|sessdata|access_key|access_token|token|sendkey|qrcode_key|key|benchmark|s)=([^&;\s'"]+)`,
)

// SanitizeURL replaces sensitive parameter values with "***".
func SanitizeURL(raw string) string {
	return sensitiveParamRe.ReplaceAllString(raw, "$1=***")
}

// SanitizeError returns err.Error() with sensitive parameter values redacted.
func SanitizeError(err error) string {
	if err == nil {
		return ""
	}
	return SanitizeURL(err.Error())
}

// HTTPStatusError represents a non-2xx HTTP response with a redacted URL.
type HTTPStatusError struct {
	Method     string
	URL        string
	StatusCode int
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("%s %s 返回 HTTP %d", e.Method, SanitizeURL(e.URL), e.StatusCode)
}

func checkStatus(resp *http.Response, method string) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	u := ""
	if resp.Request != nil && resp.Request.URL != nil {
		u = resp.Request.URL.String()
	}
	return &HTTPStatusError{
		Method:     method,
		URL:        u,
		StatusCode: resp.StatusCode,
	}
}
