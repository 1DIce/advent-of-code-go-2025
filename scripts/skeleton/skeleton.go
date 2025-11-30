// Package main makes skeletons to be filled out with solutions.
package main

import (
	"embed"
	"flag"
	"fmt"
	"github.com/1Dice/advent-of-code-go-2025/internal/util"
	"log"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed templates/*.go
var fs embed.FS

// Run makes a skeleton main.go and main_test.go file for the given day and year
func Run(day int) {
	if day > 25 || day <= 0 {
		log.Fatalf("invalid -day value, must be 1 through 25, got %v", day)
	}

	ts, err := template.ParseFS(fs, "templates/*")
	if err != nil {
		log.Fatalf("parsing tmpls directory: %s", err)
	}

	mainFilename := filepath.Join(util.CurrentWorkingDir(), "../../", fmt.Sprintf("day%02d/main.go", day))
	testFilename := filepath.Join(util.CurrentWorkingDir(), "../../", fmt.Sprintf("day%02d/main_test.go", day))
	inputFilename := filepath.Join(util.CurrentWorkingDir(), "../../", fmt.Sprintf("day%02d/input.txt", day))

	err = os.MkdirAll(filepath.Dir(mainFilename), os.ModePerm)
	if err != nil {
		log.Fatalf("making directory: %s", err)
	}

	ensureNotOverwriting(mainFilename)
	ensureNotOverwriting(testFilename)
	ensureNotOverwriting(inputFilename)

	mainFile, err := os.Create(mainFilename)
	if err != nil {
		log.Fatalf("creating main.go file: %v", err)
	}
	testFile, err := os.Create(testFilename)
	if err != nil {
		log.Fatalf("creating main_test.go file: %v", err)
	}
	_, err = os.Create(inputFilename)
	if err != nil {
		log.Fatalf("creating input.txt file: %v", err)
	}

	ts.ExecuteTemplate(mainFile, "main.go", nil)
	ts.ExecuteTemplate(testFile, "main_test.go", nil)
	fmt.Printf("templates made for day%d\n", day)
}

func ensureNotOverwriting(filename string) {
	_, err := os.Stat(filename)
	if err == nil {
		log.Fatalf("File already exists: %s", filename)
	}
}

func main() {
	day := flag.Int("day", 0, "day number 1-25")
	flag.Parse()
	Run(*day)
}
