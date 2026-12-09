package miniparsing

import (
	"io"
	"regexp"
)

type HtmlHandler struct{}

func (_ HtmlHandler) Tokenize(x io.Reader) ([]string, error) {
	return TokenizeHtml(x)
}

func (_ HtmlHandler) ExtractTitle(x io.Reader) (string, error) {

	bytes, err := io.ReadAll(x)

	if err != nil {
		return "", err
	}

	re := regexp.MustCompile(`<title>([\s\S]*?)<\/title>`)

	matches := re.FindStringSubmatch(string(bytes))

	if len(matches) > 1 {
		return matches[1], nil
	}
	return "", nil
}
