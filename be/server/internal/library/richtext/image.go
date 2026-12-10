package richtext

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	markdownImagePattern = regexp.MustCompile(`!\[[^\]]*\]\(\s*(?:<([^>\s]+)>|([^\s)]+))(?:\s+["'][^"']*["'])?\s*\)`)
	bbcodeImagePattern   = regexp.MustCompile(`(?i)\[img(?:=[^\]]*)?\]\s*([^\[\]\s]+)\s*\[/img\]`)
	htmlImagePattern     = regexp.MustCompile(`(?i)<img\b[^>]*?\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)'|([^\s"'=<>` + "`" + `]+))`)
)

// ExtractFirstImageURL extracts the earliest safe image URL appearing in
// Markdown, BBCode, or HTML rich-text content.
func ExtractFirstImageURL(content string) string {
	if strings.TrimSpace(content) == "" {
		return ""
	}

	bestPos := -1
	bestURL := ""
	consider := func(pos int, raw string) {
		candidate := sanitizeImageURL(raw)
		if candidate == "" {
			return
		}
		if bestPos == -1 || pos < bestPos {
			bestPos = pos
			bestURL = candidate
		}
	}

	for _, match := range markdownImagePattern.FindAllStringSubmatchIndex(content, -1) {
		raw := firstNonEmptySubmatch(content, match, 1, 2)
		consider(match[0], raw)
	}
	for _, match := range bbcodeImagePattern.FindAllStringSubmatchIndex(content, -1) {
		raw := firstNonEmptySubmatch(content, match, 1)
		consider(match[0], raw)
	}
	for _, match := range htmlImagePattern.FindAllStringSubmatchIndex(content, -1) {
		raw := firstNonEmptySubmatch(content, match, 1, 2, 3)
		consider(match[0], raw)
	}

	return bestURL
}

func firstNonEmptySubmatch(input string, match []int, groups ...int) string {
	for _, group := range groups {
		startIdx := group * 2
		endIdx := startIdx + 1
		if endIdx < len(match) && match[startIdx] >= 0 && match[endIdx] > match[startIdx] {
			if value := strings.TrimSpace(input[match[startIdx]:match[endIdx]]); value != "" {
				return value
			}
		}
	}
	return ""
}

func sanitizeImageURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "/") {
		if strings.HasPrefix(value, "//") {
			return ""
		}
		return value
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	return value
}
