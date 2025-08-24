package env

import (
	"fmt"
	"os"
	"strings"
)

// Load an env file and set the environment variables
func Load(envFile string) error {
	data, err := os.ReadFile(envFile)
	if err != nil {
		return fmt.Errorf("failed to read env file %s: %v", envFile, err)
	}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		value = strings.Trim(value, `"'`)

		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set env var %s: %v", key, err)
		}
	}

	return nil
}
