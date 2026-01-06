package common

import "os"

func GetMastEnv(key string) string {
	value := os.Getenv(key)

	if value == "" {
		panic("environment variable not set, key: " + key)
	}

	return value
}
