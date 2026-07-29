package main

import (
	"log"
	"os"
	"strconv"

	"httplb/internal/server"
)

func main() {
	port := readInt(os.Args[1:], "--port", "PORT", 8080)
	threadPoolSize := readInt(os.Args[1:], "--threads", "THREAD_POOL_SIZE", 10)

	if err := server.NewHTTPServer(port, threadPoolSize).Start(); err != nil {
		log.Fatal(err)
	}
}

func readInt(args []string, flagName, environmentName string, defaultValue int) int {
	value := readFlag(args, flagName)
	if value == "" {
		value = os.Getenv(environmentName)
	}
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("invalid value for %s: %s", flagName, value)
	}
	return parsed
}

func readFlag(args []string, flagName string) string {
	for index := 0; index < len(args)-1; index++ {
		if args[index] == flagName {
			return args[index+1]
		}
	}
	return ""
}
