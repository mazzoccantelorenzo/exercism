package acronym

import "strings"

func Abbreviate(s string) string {
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	var sb strings.Builder
	for _, value := range strings.Fields(s) {
		sb.WriteByte(value[0])
	}
	return strings.ToUpper(sb.String())
}
