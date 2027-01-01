package tools

import "os"

func RunnedUserMOTD() string {
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return ""
}
