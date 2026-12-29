package tools

func ChangeEmptyString(src, want string) string {
	if src == "" {
		return want
	}
	return src
}
