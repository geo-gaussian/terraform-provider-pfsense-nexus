package main

import (
	"net/url"

	"golang.org/x/net/html"
)

func attributes(node *html.Node) map[string]string {
	result := make(map[string]string, len(node.Attr))
	for _, attribute := range node.Attr {
		result[attribute.Key] = attribute.Val
	}
	return result
}

func hasInput(node *html.Node, name string) bool {
	if node.Type == html.ElementNode && node.Data == "input" && attributes(node)["name"] == name {
		return true
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if hasInput(child, name) {
			return true
		}
	}
	return false
}

func gatherForm(node *html.Node, values url.Values) {
	if node.Type == html.ElementNode {
		attr := attributes(node)
		switch node.Data {
		case "input":
			_, checked := attr["checked"]
			if attr["name"] != "" && attr["type"] != "submit" && attr["type"] != "button" &&
				(attr["type"] != "checkbox" && attr["type"] != "radio" || checked) {
				values.Add(attr["name"], attr["value"])
			}
		case "select":
			for option := node.FirstChild; option != nil; option = option.NextSibling {
				if option.Type != html.ElementNode || option.Data != "option" {
					continue
				}
				optionAttr := attributes(option)
				if _, exists := values[attr["name"]]; !exists {
					values.Set(attr["name"], optionAttr["value"])
				}
				if _, selected := optionAttr["selected"]; selected {
					values.Set(attr["name"], optionAttr["value"])
					break
				}
			}
		case "textarea":
			if node.FirstChild != nil && node.FirstChild.Type == html.TextNode {
				values.Set(attr["name"], node.FirstChild.Data)
			}
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		gatherForm(child, values)
	}
}
