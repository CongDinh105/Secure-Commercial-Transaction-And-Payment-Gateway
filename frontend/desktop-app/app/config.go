package main

import (
	"fmt"
	"os"
	"strings"
)

func loadBackendURL() (string, error) {
	if value := strings.TrimSpace(os.Getenv("BACKEND_URL")); value != "" {
		return strings.TrimRight(value, "/"), nil
	}
	file, err := os.Open(".env")
	if err != nil {
		return "", fmt.Errorf("backend URL missing: set BACKEND_URL or create .env from .env.example")
	}
	defer file.Close()
	buf := make([]byte, 16*1024)
	n, _ := file.Read(buf)
	for _, line := range strings.Split(string(buf[:n]), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "BACKEND_URL=") {
			value := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "BACKEND_URL=")), "\"'")
			if value != "" {
				return strings.TrimRight(value, "/"), nil
			}
		}
	}
	return "", fmt.Errorf("BACKEND_URL is empty in .env")
}
