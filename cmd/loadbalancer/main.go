package main

import (
	"log"
	"os"
	"strconv"

	"httplb/internal/loadbalancer"
)

func main() {
	configPath := readString(os.Args[1:], "--config", "BACKENDS_CONFIG", "backends.json")
	config, err := loadbalancer.LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	port := readInt(os.Args[1:], "--port", "PORT", 8080)
	if err := loadbalancer.NewLoadBalancer(port, config).Start(); err != nil {
		log.Fatal(err)
	}
}

func readString(args []string, flagName, environmentName, defaultValue string) string {
	value := readFlag(args, flagName)
	if value == "" {
		value = os.Getenv(environmentName)
	}
	if value == "" {
		return defaultValue
	}
	return value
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
