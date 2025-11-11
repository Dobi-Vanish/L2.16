package parser

import (
	"net/url"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

// ParseHTML извлекает все ссылки и ресурсы из HTML
func ParseHTML(content []byte, baseURL *url.URL) ([]string, []string, error) {
	doc, err := html.Parse(strings.NewReader(string(content)))
	if err != nil {
		return nil, nil, err
	}

	var links []string     // Ссылки на другие страницы
	var resources []string // Ресурсы (CSS, JS, изображения)

	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a":
				if href := getAttr(n, "href"); href != "" {
					if absoluteURL := toAbsoluteURL(href, baseURL); absoluteURL != "" {
						links = append(links, absoluteURL)
					}
				}
			case "link":
				if rel := getAttr(n, "rel"); rel == "stylesheet" {
					if href := getAttr(n, "href"); href != "" {
						if absoluteURL := toAbsoluteURL(href, baseURL); absoluteURL != "" {
							resources = append(resources, absoluteURL)
						}
					}
				}
			case "script":
				if src := getAttr(n, "src"); src != "" {
					if absoluteURL := toAbsoluteURL(src, baseURL); absoluteURL != "" {
						resources = append(resources, absoluteURL)
					}
				}
			case "img":
				if src := getAttr(n, "src"); src != "" {
					if absoluteURL := toAbsoluteURL(src, baseURL); absoluteURL != "" {
						resources = append(resources, absoluteURL)
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}

	extract(doc)
	return links, resources, nil
}

// UpdateLinksToLocal заменяет абсолютные ссылки на локальные в HTML
func UpdateLinksToLocal(content []byte, baseURL *url.URL, outputDir string) []byte {
	doc, err := html.Parse(strings.NewReader(string(content)))
	if err != nil {
		return content
	}

	var update func(*html.Node)
	update = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a", "link", "script", "img":
				var attr string
				switch n.Data {
				case "a", "link":
					attr = "href"
				case "script", "img":
					attr = "src"
				}

				for i, a := range n.Attr {
					if a.Key == attr {
						if absoluteURL := toAbsoluteURL(a.Val, baseURL); absoluteURL != "" {
							parsedURL, err := url.Parse(absoluteURL)
							if err == nil && parsedURL.Host == baseURL.Host {
								localPath := urlToLocalPath(parsedURL, outputDir)
								n.Attr[i].Val = localPath
							}
						}
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			update(c)
		}
	}

	update(doc)

	var buf strings.Builder
	html.Render(&buf, doc)
	return []byte(buf.String())
}

func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func toAbsoluteURL(link string, baseURL *url.URL) string {
	if link == "" || strings.HasPrefix(link, "#") || strings.HasPrefix(link, "javascript:") {
		return ""
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return ""
	}

	return baseURL.ResolveReference(parsed).String()
}

func urlToLocalPath(parsedURL *url.URL, outputDir string) string {
	urlPath := parsedURL.Path
	if urlPath == "" || strings.HasSuffix(urlPath, "/") {
		urlPath = "/index.html"
	}

	// Создаем относительный путь от корневой директории
	localPath := filepath.Join(parsedURL.Host, urlPath)
	return filepath.ToSlash(localPath) // Для кроссплатформенности
}
