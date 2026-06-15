package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type config struct {
	GithubUsername string `yaml:"github_username"`
}

func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	dir := filepath.Join(home, ".config", "goforge")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("could not create config directory: %w", err)
	}
	return dir, nil
}

func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// InitGoModule runs `go mod init github.com/<username>/<projectName>` inside
// the generated project directory. If projectName is ".", it resolves the
// actual directory name from output so the module path is always clean.
func InitGoModule(projectName, output, githubUsername string) error {
	projectDir := filepath.Join(output, projectName)
	moduleName := projectName

	if projectName == "." {
		abs, err := filepath.Abs(output)
		if err != nil {
			return fmt.Errorf("could not resolve current directory: %w", err)
		}
		projectDir = output
		moduleName = filepath.Base(abs)
	}

	if _, err := os.Stat(filepath.Join(projectDir, "go.mod")); err == nil {
		return nil
	}

	modulePath := fmt.Sprintf("github.com/%s/%s", githubUsername, moduleName)
	cmd := exec.Command("go", "mod", "init", modulePath)
	cmd.Dir = projectDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go mod init failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// GetGithubUsername resolves the GitHub username.
// Priority: GITHUB_USERNAME env var → ~/.config/goforge/config.yaml
func GetGithubUsername() string {
	if u := os.Getenv("GITHUB_USERNAME"); u != "" {
		return strings.TrimSpace(u)
	}

	path, err := configPath()
	if err != nil {
		return ""
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return ""
	}

	return strings.TrimSpace(cfg.GithubUsername)
}

// SaveGithubUsername persists the username to ~/.config/goforge/config.yaml.
func SaveGithubUsername(username string) error {
	dir, err := configDir()
	if err != nil {
		return err
	}

	cfg := config{GithubUsername: username}
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("could not marshal config: %w", err)
	}

	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("could not write config file: %w", err)
	}
	return nil
}
