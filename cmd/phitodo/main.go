package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/config"
	"github.com/sebherzinger/phitodo-tui/internal/repository"
	"github.com/sebherzinger/phitodo-tui/internal/tui"
	"github.com/sebherzinger/phitodo-tui/internal/utils"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Printf("phitodo v%s\n", version)
			return
		case "help", "--help", "-h":
			printHelp()
			return
		case "export":
			runExport()
			return
		case "import":
			runImport()
			return
		case "import-web":
			runImportWeb()
			return
		}
	}

	runTUI()
}

func printHelp() {
	fmt.Println("phitodo - A terminal task manager")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  phitodo              Start the TUI application")
	fmt.Println("  phitodo export       Export data to JSON file")
	fmt.Println("  phitodo import FILE  Import data from phitodo export")
	fmt.Println("  phitodo import-web FILE  Import from web app backup")
	fmt.Println("  phitodo version      Show version")
	fmt.Println("  phitodo help         Show this help")
	fmt.Println()
	fmt.Println("Data is stored in ~/.phitodo/")
	fmt.Println()
	fmt.Println("Keyboard shortcuts in TUI:")
	fmt.Println("  1-8, 0     Switch views (Inbox, Today, etc.)")
	fmt.Println("  j/k, ↑/↓   Navigate")
	fmt.Println("  a          Add new task")
	fmt.Println("  e          Edit task")
	fmt.Println("  d          Delete task")
	fmt.Println("  Space/x    Toggle complete")
	fmt.Println("  /          Search")
	fmt.Println("  ?          Help")
	fmt.Println("  q          Quit")
}

func runExport() {
	dataDir, err := config.GetDataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	repo, err := repository.NewRepository(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer repo.Close()

	tasks, _ := repo.GetAllTasks()
	projects, _ := repo.GetAllProjects()
	tags, _ := repo.GetAllTags()

	exportPath := "phitodo-export.json"
	if len(os.Args) > 2 {
		exportPath = os.Args[2]
	}

	if err := utils.ExportToFile(exportPath, tasks, projects, tags, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Error exporting: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Exported %d tasks, %d projects, %d tags to %s\n",
		len(tasks), len(projects), len(tags), exportPath)
}

func runImport() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: phitodo import FILE")
		os.Exit(1)
	}

	importPath := os.Args[2]
	data, err := utils.ImportFromFile(importPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	if err := saveImportedData(data); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Imported %d tasks, %d projects, %d tags\n",
		len(data.Tasks), len(data.Projects), len(data.Tags))
}

func runImportWeb() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: phitodo import-web FILE")
		os.Exit(1)
	}

	importPath := os.Args[2]

	// Check for common web app export locations
	if importPath == "" {
		// Try default locations
		home, _ := os.UserHomeDir()
		candidates := []string{
			filepath.Join(home, "Downloads", "phitodo-backup.json"),
			filepath.Join(home, "phitodo-backup.json"),
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				importPath = c
				break
			}
		}
	}

	data, err := utils.ImportWebAppBackup(importPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	if err := saveImportedData(data); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Imported %d tasks, %d projects, %d tags from web app backup\n",
		len(data.Tasks), len(data.Projects), len(data.Tags))
}

func saveImportedData(data *utils.ExportData) error {
	dataDir, err := config.GetDataDir()
	if err != nil {
		return err
	}

	repo, err := repository.NewRepository(dataDir)
	if err != nil {
		return err
	}
	defer repo.Close()

	// Save projects first (tasks may reference them)
	for _, project := range data.Projects {
		if err := repo.SaveProject(&project); err != nil {
			return fmt.Errorf("saving project %s: %w", project.Name, err)
		}
	}

	// Save tags
	for _, tag := range data.Tags {
		if err := repo.SaveTag(&tag); err != nil {
			return fmt.Errorf("saving tag %s: %w", tag.Name, err)
		}
	}

	// Save sections
	for _, section := range data.Sections {
		if err := repo.SaveSection(&section); err != nil {
			return fmt.Errorf("saving section %s: %w", section.Name, err)
		}
	}

	// Save tasks
	for _, task := range data.Tasks {
		if err := repo.SaveTask(&task); err != nil {
			return fmt.Errorf("saving task %s: %w", task.Title, err)
		}
	}

	return nil
}

func runTUI() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Get data directory
	dataDir, err := config.GetDataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting data directory: %v\n", err)
		os.Exit(1)
	}

	// Initialize repository
	repo, err := repository.NewRepository(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing database: %v\n", err)
		os.Exit(1)
	}
	defer repo.Close()

	// Create and run the TUI
	model := tui.NewModel(cfg, repo)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}
}
