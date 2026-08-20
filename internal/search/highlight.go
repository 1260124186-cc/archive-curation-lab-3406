package search

import "strings"

type Fragment struct {
	Text  string
	Match bool
}

func Highlight(text, query string) []Fragment {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Fragment{{Text: text}}
	}
	lower, wanted := strings.ToLower(text), strings.ToLower(query)
	index := strings.Index(lower, wanted)
	if index < 0 {
		return []Fragment{{Text: text}}
	}
	end := index + len(query)
	return []Fragment{{Text: text[:index]}, {Text: text[index:end], Match: true}, {Text: text[end:]}}
}

func JoinFragments(fragments []Fragment) string {
	result := strings.Builder{}
	for _, fragment := range fragments {
		result.WriteString(fragment.Text)
	}
	return result.String()
}
