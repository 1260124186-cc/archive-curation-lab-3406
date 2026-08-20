package review

import "strings"

type Score struct {
	Completeness int
	Provenance   int
	Clarity      int
}

func (score Score) Total() int { return score.Completeness + score.Provenance + score.Clarity }
func (score Score) Passing() bool {
	return score.Completeness >= 2 && score.Provenance >= 2 && score.Clarity >= 2
}
func ParseScore(values []string) Score {
	result := Score{}
	for index, value := range values {
		number := 0
		for _, char := range strings.TrimSpace(value) {
			if char >= '0' && char <= '9' {
				number = number*10 + int(char-'0')
			}
		}
		switch index {
		case 0:
			result.Completeness = number
		case 1:
			result.Provenance = number
		case 2:
			result.Clarity = number
		}
	}
	return result
}
