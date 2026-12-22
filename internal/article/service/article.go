package articleservice

import (
	"strings"
	"unicode/utf8"
)

type Input struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (in *Input) Validate() bool {
	in.Title = strings.TrimSpace(in.Title)
	return in.Title != "" && utf8.RuneCountInString(in.Title) <= 255 &&
		strings.TrimSpace(in.Content) != "" && !strings.ContainsRune(in.Title, 0) && !strings.ContainsRune(in.Content, 0)
}
