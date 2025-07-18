package utility

import "regexp"

func Sanitize(name string) string {
	reg := regexp.MustCompile(`[^\w\d\s_-]`)
	return reg.ReplaceAllString(name, "")
}
