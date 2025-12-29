package config

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
)

type Credential struct {
	Username string
	Password string
}

// LoadCredentials reads credentials from file in format [username]password
func LoadCredentials(filepath string) ([]Credential, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open credentials file: %w", err)
	}
	defer file.Close()

	var credentials []Credential
	scanner := bufio.NewScanner(file)
	re := regexp.MustCompile(`^\[(.+?)\](.+)$`)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if line == "" {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if matches == nil {
			return nil, fmt.Errorf("invalid format at line %d: %s", lineNum, line)
		}

		credentials = append(credentials, Credential{
			Username: matches[1],
			Password: matches[2],
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading credentials file: %w", err)
	}

	if len(credentials) == 0 {
		return nil, fmt.Errorf("no credentials found in file")
	}

	return credentials, nil
}
