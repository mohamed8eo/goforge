package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Template struct {
	Name string
	Path string
}

type Project struct {
	Structure map[string]any
}

type Node map[string]any

var (
	projectName       string
	choice            int8
	existingTemplates = map[int8]Template{
		1: {Name: "Clean Architecture", Path: "templates/clean-architecture.yaml"},
		2: {Name: "Layered", Path: "templates/layered.yaml"},
		3: {Name: "Standard", Path: "templates/standard.yaml"},
	}
)

func FindDefaultConfig() (string, error) {
	fmt.Println("🚀 Welcome to gostart! Let's scaffold your new Go project.")
	fmt.Println()

	fmt.Println("📦 What would you like to name your project?")
	fmt.Print("  > ")
	fmt.Scan(&projectName)
	fmt.Printf("  ✔ Got it — project name set to \"%s\"\n\n", projectName)

	fmt.Println("🏗  Choose a project structure:")
	for id, t := range existingTemplates {
		fmt.Printf("  [%d] %s\n", id, t.Name)
	}
	fmt.Print("\n  > ")
	fmt.Scan(&choice)

	if template, ok := existingTemplates[choice]; ok {
		fmt.Printf("  ✔ Using \"%s\" template\n\n", template.Name)
		return template.Path, nil
	}

	return "", errors.New("invalid choice — please pick one of the listed numbers")
}

func Run(file string, output string, dryRun, force bool) error {
	fmt.Println("⚙  Reading template...")
	fileContent, err := Files.ReadFile(file)
	if err != nil {
		return fmt.Errorf("could not read template file: %w", err)
	}
	fmt.Println("  ✔ Template loaded")

	fmt.Println("📄 Parsing project structure...")
	var project Project
	if err := yaml.Unmarshal(fileContent, &project); err != nil {
		return fmt.Errorf("failed to parse template YAML: %w", err)
	}
	fmt.Println("  ✔ Structure parsed successfully\n")

	// ── Preview ────────────────────────────────────────────────────────────
	fmt.Println("📋 Here's what will be created:\n")
	fmt.Printf("  %s/\n", projectName)
	printTree(Node(project.Structure), "  ", true)
	fmt.Println()

	// ── Confirmation ───────────────────────────────────────────────────────
	fmt.Print("❓ Does this look good? [y/N] ")
	var answer string
	fmt.Scan(&answer)
	if strings.ToLower(strings.TrimSpace(answer)) != "y" {
		fmt.Println("\n  Aborted. Nothing was written to disk.")
		return nil
	}
	fmt.Println()

	// ── Apply ──────────────────────────────────────────────────────────────
	fmt.Printf("📁 Creating project directory \"%s\"...\n", projectName)
	if err := os.MkdirAll(projectName, 0o755); err != nil {
		return fmt.Errorf("could not create project directory: %w", err)
	}

	fmt.Println("🔨 Generating files and folders...")
	if err := createStructure(projectName, project.Structure); err != nil {
		return err
	}

	fmt.Printf("\n✅ Done! Your project \"%s\" is ready.\n", projectName)
	fmt.Printf("   cd %s && go mod init %s\n\n", projectName, projectName)
	return nil
}

// printTree renders the node map as a tree, mimicking the `tree` command.
// prefix is the indentation carried down from the parent level.
// rootLevel tells it we're printing the top-level children (no extra indent needed).
func printTree(node Node, prefix string, rootLevel bool) {
	// Sort keys so the output is deterministic (maps are unordered in Go).
	keys := make([]string, 0, len(node))
	for k := range node {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for i, key := range keys {
		isLast := i == len(keys)-1

		// Pick the right connector and the prefix the children will inherit.
		connector := "├── "
		childPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			childPrefix = prefix + "    "
		}

		switch v := node[key].(type) {
		case map[string]any:
			// Directory — print with trailing slash and recurse.
			fmt.Printf("%s%s%s/\n", prefix, connector, key)
			printTree(Node(v), childPrefix, false)
		case string:
			// File — just print the name.
			fmt.Printf("%s%s%s\n", prefix, connector, key)
		case nil:
			// Empty file / placeholder.
			fmt.Printf("%s%s%s\n", prefix, connector, key)
		}
	}
}

func createStructure(path string, node Node) error {
	for name, val := range node {
		fullPath := filepath.Join(path, name)
		switch v := val.(type) {
		case string:
			fmt.Printf("  + %s\n", fullPath)
			if err := os.WriteFile(fullPath, []byte(v), 0o644); err != nil {
				return fmt.Errorf("failed to write file \"%s\": %w", fullPath, err)
			}
		case map[string]any:
			fmt.Printf("  📂 %s/\n", fullPath)
			if err := os.MkdirAll(fullPath, 0o755); err != nil {
				return fmt.Errorf("failed to create directory \"%s\": %w", fullPath, err)
			}
			if err := createStructure(fullPath, Node(v)); err != nil {
				return err
			}
		}
	}
	return nil
}
