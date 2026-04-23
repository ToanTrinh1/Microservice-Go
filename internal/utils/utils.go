package utils

import "fmt"

func GetUserkey(hasKey string) string {
	return fmt.Sprintf("u:%s:otp", hasKey)
}
