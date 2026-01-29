package main

import (
	"io"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

type HTMLParser struct {
	reader io.Reader
}

func NewHTMLParser(reader io.Reader) *HTMLParser {
	return &HTMLParser{reader: reader}
}

func (p *HTMLParser) Parse(baseURL *url.URL) ([]string, []*FormInfo) {
	doc, err := html.Parse(p.reader)
	if err != nil {
		return nil, nil
	}

	links := make([]string, 0)
	forms := make([]*FormInfo, 0)

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "a":
				if href := getAttr(n, "href"); href != "" {
					if resolved := resolveURL(href, baseURL); resolved != "" {
						links = append(links, resolved)
					}
				}
			case "form":
				formInfo := p.parseForm(n, baseURL)
				if formInfo != nil {
					forms = append(forms, formInfo)
				}
			case "script":
				if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
					jsLinks := extractJSLinks(n.FirstChild.Data, baseURL)
					links = append(links, jsLinks...)
				}
			}
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			traverse(child)
		}
	}

	traverse(doc)
	return links, forms
}

func (p *HTMLParser) parseForm(n *html.Node, baseURL *url.URL) *FormInfo {
	action := getAttr(n, "action")
	method := strings.ToUpper(getAttr(n, "method"))
	if method == "" {
		method = "GET"
	}

	resolvedAction := resolveURL(action, baseURL)
	if resolvedAction == "" {
		resolvedAction = baseURL.String()
	}

	fields := make([]FormField, 0)
	var extractFields func(*html.Node)
	extractFields = func(node *html.Node) {
		if node.Type == html.ElementNode {
			if node.Data == "input" || node.Data == "select" || node.Data == "textarea" {
				name := getAttr(node, "name")
				fieldType := getAttr(node, "type")
				value := getAttr(node, "value")

				if name != "" {
					fields = append(fields, FormField{
						Name:  name,
						Type:  fieldType,
						Value: value,
					})
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			extractFields(child)
		}
	}
	extractFields(n)

	return &FormInfo{
		Action: resolvedAction,
		Method: method,
		Fields: fields,
	}
}

func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func resolveURL(href string, base *url.URL) string {
	if href == "" || href == "#" {
		return ""
	}

	parsedHref, err := url.Parse(href)
	if err != nil {
		return ""
	}

	resolvedURL := base.ResolveReference(parsedHref)

	if resolvedURL.Host != base.Host {
		return ""
	}

	return resolvedURL.String()
}

func extractJSLinks(js string, baseURL *url.URL) []string {
	links := make([]string, 0)

	urlRegex := regexp.MustCompile(`['"]([/a-zA-Z0-9._~:/?#\[\]@!$&'()*+,;=-]+\?[a-zA-Z0-9._~:/?#\[\]@!$&'()*+,;=%-]+)['"]`)
	matches := urlRegex.FindAllStringSubmatch(js, -1)

	for _, match := range matches {
		if len(match) > 1 {
			if resolved := resolveURL(match[1], baseURL); resolved != "" {
				links = append(links, resolved)
			}
		}
	}

	return links
}
