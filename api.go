package Golang

import (
	"strings"

	"github.com/anaskhan96/soup"
)

type Api struct{}

func (a *Api) Get(url string) (string, error) {
	// soupify
	soup, err := soup.Get(url)
	if err != nil {
		return "", err
	}
	doc, err := Soupify(soup)
	if err != nil {
		return "", err
	}
	return doc, nil
}

func (a *Api) StringBuilder(url string) string {
	var str strings.Builder
	str.WriteString("https://")
	str.WriteString(url)
	return str.String()
}

func Soupify(html string) (string, error) {
	doc := soup.HTMLParse(html)
	quotes := doc.FindAll("div", "class", "quote")
	var result strings.Builder
	for _, el := range quotes {
		text := el.Find("span", "class", "text").Text()
		if text != "" {
			result.WriteString(text)
			result.WriteString(" - ")
		}
		author := el.Find("small", "class", "author").Text()
		if author != "" {
			result.WriteString(author)
		}
		result.WriteString("\n")
	}
	return result.String(), nil
}
