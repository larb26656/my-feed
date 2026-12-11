package pagemeta

import (
	"bytes"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const (
	minTitleRunes       = 3
	maxTitleRunes       = 255
	maxDescriptionRunes = 1000
)

type headMetadata struct {
	Title       string
	Description string
	Thumbnail   *string
	PublishedAt *time.Time
}

type collectedMeta struct {
	title  string
	values map[string]string
}

// parseHead reads bookmark metadata from the document head.
// Title preference is og:title, twitter:title, then the document title, then link.
// Description preference is og:description, twitter:description, then meta name="description".
// Thumbnail preference is og:image, then twitter:image, resolved against pageURL.
func parseHead(body []byte, pageURL *url.URL, link string) headMetadata {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return headMetadata{Title: truncateRunes(strings.TrimSpace(link), maxTitleRunes)}
	}
	collected := collectedMeta{values: map[string]string{}}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "head" {
			collectHead(n, &collected)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return headMetadata{
		Title:       chooseTitle(collected.values["og:title"], collected.values["twitter:title"], collected.title, link),
		Description: chooseDescription(collected.values["og:description"], collected.values["twitter:description"], collected.values["description"]),
		Thumbnail:   chooseThumbnail(pageURL, collected.values["og:image"], collected.values["twitter:image"]),
		PublishedAt: parsePublished(collected.values["article:published_time"]),
	}
}

func collectHead(head *html.Node, collected *collectedMeta) {
	for c := head.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		switch c.Data {
		case "title":
			if collected.title == "" {
				collected.title = strings.TrimSpace(textContent(c))
			}
		case "meta":
			addMeta(c, collected)
		default:
			collectHead(c, collected)
		}
	}
}

func addMeta(n *html.Node, collected *collectedMeta) {
	key := strings.ToLower(strings.TrimSpace(attr(n, "property")))
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(attr(n, "name")))
	}
	if key == "" {
		return
	}
	content := strings.TrimSpace(attr(n, "content"))
	if content == "" {
		return
	}
	if _, exists := collected.values[key]; exists {
		return
	}
	collected.values[key] = content
}

func chooseTitle(og, twitter, docTitle, link string) string {
	for _, candidate := range []string{og, twitter, docTitle} {
		candidate = strings.TrimSpace(candidate)
		if utf8.RuneCountInString(candidate) >= minTitleRunes {
			return truncateRunes(candidate, maxTitleRunes)
		}
	}
	return truncateRunes(strings.TrimSpace(link), maxTitleRunes)
}

func chooseDescription(og, twitter, meta string) string {
	for _, candidate := range []string{og, twitter, meta} {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" {
			return truncateRunes(candidate, maxDescriptionRunes)
		}
	}
	return ""
}

func chooseThumbnail(base *url.URL, candidates ...string) *string {
	if base == nil {
		return nil
	}
	for _, raw := range candidates {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		ref, err := url.Parse(raw)
		if err != nil {
			continue
		}
		resolved := base.ResolveReference(ref)
		if !strings.EqualFold(resolved.Scheme, "http") && !strings.EqualFold(resolved.Scheme, "https") {
			continue
		}
		if resolved.Hostname() == "" {
			continue
		}
		resolved.Scheme = strings.ToLower(resolved.Scheme)
		value := resolved.String()
		return &value
	}
	return nil
}

func parsePublished(raw string) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		parsed, err := time.Parse(layout, raw)
		if err != nil {
			continue
		}
		utc := parsed.UTC()
		return &utc
	}
	return nil
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || s == "" || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}
