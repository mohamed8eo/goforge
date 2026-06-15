package scaffold

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github/mohamed8eo/goforge/internal/config"
	"gopkg.in/yaml.v3"
)

type Template struct {
	Name        string
	Path        string
	Description string
}

type Project struct {
	Structure map[string]any
}

type Node map[string]any

var catalog = []Template{
	{
		Name:        "Clean Architecture",
		Path:        "templates/clean-architecture.yaml",
		Description: "Separate delivery, use cases, repositories, and entities.",
	},
	{
		Name:        "Layered",
		Path:        "templates/layered.yaml",
		Description: "Handlers, services, and repositories in classic layers.",
	},
	{
		Name:        "Standard",
		Path:        "templates/standard.yaml",
		Description: "Full layout with deployments, tests, docs, and tooling.",
	},
	{
		Name:        "Custom",
		Path:        "custom",
		Description: "Use your own template YAML file.",
	},
}

func Catalog() []Template {
	out := make([]Template, len(catalog))
	copy(out, catalog)
	return out
}

func LoadProject(templatePath string) (Project, error) {
	var fileContent []byte
	var err error

	// Try reading from embedded files first
	fileContent, err = Files.ReadFile(templatePath)
	if err != nil {
		// If not found in embedded, try reading from disk
		fileContent, err = os.ReadFile(templatePath)
		if err != nil {
			return Project{}, fmt.Errorf("could not read template file: %w", err)
		}
	}

	var project Project
	if err := yaml.Unmarshal(fileContent, &project); err != nil {
		return Project{}, fmt.Errorf("failed to parse template YAML: %w", err)
	}
	return project, nil
}

func ValidateProjectName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("project name is required")
	}
	if strings.ContainsAny(name, `/\`) {
		return errors.New("project name cannot contain slashes")
	}
	return nil
}

func RenderProjectTree(projectName string, structure map[string]any) string {
	if strings.TrimSpace(projectName) == "" {
		projectName = "project"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "  %s/\n", projectName)
	renderTree(&sb, Node(structure), "  ")
	return sb.String()
}

func renderTree(sb *strings.Builder, node Node, prefix string) {
	keys := make([]string, 0, len(node))
	for k := range node {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for i, key := range keys {
		isLast := i == len(keys)-1

		connector := "├── "
		childPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			childPrefix = prefix + "    "
		}

		switch v := node[key].(type) {
		case map[string]any:
			fmt.Fprintf(sb, "%s%s%s/\n", prefix, connector, key)
			renderTree(sb, Node(v), childPrefix)
		case string:
			fmt.Fprintf(sb, "%s%s%s\n", prefix, connector, key)
		case nil:
			fmt.Fprintf(sb, "%s%s%s\n", prefix, connector, key)
		}
	}
}

func Generate(projectName, templatePath, output string, dryRun, force bool) error {
	if err := ValidateProjectName(projectName); err != nil {
		return err
	}

	project, err := LoadProject(templatePath)
	if err != nil {
		return err
	}

	projectRoot := filepath.Join(output, projectName)
	if dryRun {
		return nil
	}

	if err := os.MkdirAll(projectRoot, 0o755); err != nil {
		return fmt.Errorf("could not create project directory: %w", err)
	}

	if err := createStructure(projectRoot, project.Structure, force); err != nil {
		return err
	}

	// Auto-initialize go module
	cfg, _ := config.LoadConfig()
	username := cfg.GithubUsername
	if username == "" {
		username = "<your-username>"
	}

	cmd := exec.Command("go", "mod", "init", fmt.Sprintf("github.com/%s/%s", username, projectName))
	cmd.Dir = projectRoot
	if err := cmd.Run(); err != nil {
		fmt.Printf("Warning: failed to initialize go module in %s: %v\n", projectRoot, err)
	}

	return nil
}

func Run(file, projectName, output string, dryRun, force bool) error {
	project, err := LoadProject(file)
	if err != nil {
		return err
	}

	if err := ValidateProjectName(projectName); err != nil {
		return err
	}

	fmt.Println("📋 Here's what will be created:\n")
	fmt.Print(RenderProjectTree(projectName, project.Structure))

	fmt.Print("\n❓ Does this look good? [y/N] ")
	var answer string
	fmt.Scan(&answer)
	if strings.ToLower(strings.TrimSpace(answer)) != "y" {
		fmt.Println("\n  Aborted. Nothing was written to disk.")
		return nil
	}
	fmt.Println()

	projectRoot := filepath.Join(output, projectName)
	if dryRun {
		fmt.Println("  Dry run — nothing was written to disk.")
		return nil
	}

	fmt.Printf("📁 Creating project directory \"%s\"...\n", projectRoot)
	if err := os.MkdirAll(projectRoot, 0o755); err != nil {
		return fmt.Errorf("could not create project directory: %w", err)
	}

	fmt.Println("🔨 Generating files and folders...")
	if err := createStructure(projectRoot, project.Structure, force); err != nil {
		return err
	}

	fmt.Printf("\n✅ Done! Your project \"%s\" is ready.\n", projectName)
	cfg, _ := config.LoadConfig()
	username := cfg.GithubUsername
	if username == "" {
		username = "<your-username>"
	}
	fmt.Printf("   cd %s && go mod init github.com/%s/%s\n\n", projectRoot, username, projectName)
	return nil
}

func createStructure(path string, node Node, force bool) error {
	for name, val := range node {
		fullPath := filepath.Join(path, name)
		switch v := val.(type) {
		case string:
			if _, err := os.Stat(fullPath); err == nil && !force {
				continue
			}
			if err := os.WriteFile(fullPath, []byte(v), 0o644); err != nil {
				return fmt.Errorf("failed to write file \"%s\": %w", fullPath, err)
			}
		case map[string]any:
			if err := os.MkdirAll(fullPath, 0o755); err != nil {
				return fmt.Errorf("failed to create directory \"%s\": %w", fullPath, err)
			}
			if err := createStructure(fullPath, Node(v), force); err != nil {
				return err
			}
		}
	}
	return nil
}
