package miniparsing

import (
	"io"
)

type TextHandler struct{}

func (_ TextHandler) Tokenize(x io.Reader) ([]string, error) {
	return TokenizePlaintext(x)
}

func (_ TextHandler) ExtractTitle(_ io.Reader) (string, error) {
	return "", nil
}
