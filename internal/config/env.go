// Package config loads local settings (such as API keys) from a .env file.
//
// Loading happens in init(), so any package that imports config — directly or
// indirectly (e.g. via internal/provider) — has the .env values available in
// os.Getenv before main() starts. Variables already exported in the shell take
// precedence over values in .env.
package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const zhipuAPIKeyEnv = "ZHIPU_API_KEY"

func init() {
	if path, ok := findEnvFile(); ok {
		_ = godotenv.Load(path)
	}
}

// findEnvFile walks up from the current working directory looking for a .env
// file, so it works whether the program is started from the repo root or from
// a subdirectory such as cmd/claw.
func findEnvFile() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		candidate := filepath.Join(dir, ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// ZhipuAPIKey returns the Zhipu (Z.ai) API key, or "" if it is not set.
func ZhipuAPIKey() string {
	return os.Getenv(zhipuAPIKeyEnv)
}
