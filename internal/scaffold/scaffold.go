package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mohamed8eo/goforge/internal/config"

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

	fileContent, err = Files.ReadFile(templatePath)
	if err != nil {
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

// Generate creates the project directory structure from a template.
// go mod init is handled separately via InitGoModule (called by TUI or Run).
func Generate(projectName, templatePath, output string, dryRun, force bool) error {
	if err := ValidateProjectName(projectName); err != nil && projectName != "." {
		return err
	}

	project, err := LoadProject(templatePath)
	if err != nil {
		return err
	}

	projectRoot := output
	if projectName != "." {
		projectRoot = filepath.Join(output, projectName)
	}

	if dryRun {
		return nil
	}

	if err := os.MkdirAll(projectRoot, 0o755); err != nil {
		return fmt.Errorf("could not create project directory: %w", err)
	}

	return createStructure(projectRoot, project.Structure, force)
}

// Run is the non-TUI CLI path: preview → confirm → generate → go mod init.
func Run(file, projectName, output string, dryRun, force bool) error {
	project, err := LoadProject(file)
	if err != nil {
		return err
	}

	if err := ValidateProjectName(projectName); err != nil && projectName != "." {
		return err
	}

	displayProjectName := projectName
	if projectName == "." {
		absPath, _ := filepath.Abs(output)
		displayProjectName = filepath.Base(absPath)
	}

	fmt.Println("📋 Here's what will be created:")
	fmt.Print(RenderProjectTree(displayProjectName, project.Structure))

	fmt.Print("\n❓ Does this look good? [y/N] ")
	var answer string
	fmt.Scan(&answer)
	if strings.ToLower(strings.TrimSpace(answer)) != "y" {
		fmt.Println("\n  Aborted. Nothing was written to disk.")
		return nil
	}
	fmt.Println()

	if err := Generate(projectName, file, output, dryRun, force); err != nil {
		return err
	}

	if !dryRun {
		username := config.GetGithubUsername()
		if err := config.InitGoModule(projectName, output, username); err != nil {
			fmt.Printf("Warning: %s\n", err)
		}
	}

	projectPath := output
	if projectName != "." {
		projectPath = filepath.Join(output, projectName)
	}

	fmt.Printf("\n✅ Project created successfully.\n")
	if projectName != "." {
		fmt.Printf("   cd %s\n", projectPath)
	}
	fmt.Println()
	return nil
}

func createStructure(path string, node Node, force bool) error {
	for name, val := range node {
		// Skip go.mod/go.sum placeholders — InitGoModule handles those.
		if (name == "go.mod" || name == "go.sum") && val == "" {
			continue
		}

		fullPath := filepath.Join(path, name)
		switch v := val.(type) {
		case string:
			if _, err := os.Stat(fullPath); err == nil && !force {
				continue
			}
			if err := os.WriteFile(fullPath, []byte(v), 0o644); err != nil {
				return fmt.Errorf("failed to write file %q: %w", fullPath, err)
			}
		case map[string]any:
			if err := os.MkdirAll(fullPath, 0o755); err != nil {
				return fmt.Errorf("failed to create directory %q: %w", fullPath, err)
			}
			if err := createStructure(fullPath, Node(v), force); err != nil {
				return err
			}
		}
	}
	return nil
}
