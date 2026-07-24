package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// ANSI color codes
const (
	Yellow = "\033[33m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Reset  = "\033[0m"
)

// Package manager implementation structure:
// 1. Main struct (e.g. ScoopPackages)
// 2. Function to create the data file
// 3. load method
// 4. isInstalled method

// struct for data from scoop.json
type ScoopPackages struct {
	Apps []struct {
		Name string `json:"Name"`
	} `json:"apps"`
}

// decode the JSON data into the struct.
func (p *ScoopPackages) load() {
	file, err := os.ReadFile(jsonDataPath("scoop.json"))
	must(err)
	err = json.Unmarshal(file, &p)
	must(err)
}

// notify if a package is installed or not
func (p *ScoopPackages) isInstalled(target string) bool {
	var appIndex int

	// Check each app against the target.
	for i := range p.Apps {
		if p.Apps[i].Name == target {
			fmt.Printf("You have %s installed in Scoop\n", p.Apps[i].Name)
			appIndex = i
			break

		}
	}
	if p.Apps[appIndex].Name != target {
		fmt.Printf("You don't have %s installed in Scoop\n\n", target)
		return false

	}
	return true
}

// struct for data from winget.json
type WingetPackages struct {
	Sources []struct {
		Packages []struct {
			Id    string `json:"PackageIdentifier"`
			Alias []string
		} `json:"Packages"`
	} `json:"Sources"`
}

func (p *WingetPackages) load() {
	file, err := os.ReadFile(jsonDataPath("winget.json"))
	must(err)
	err = json.Unmarshal(file, &p)
	must(err)
}

func (p *WingetPackages) isInstalled(target string) bool {
	var appIndex int
	for i := range p.Sources[0].Packages {
		if p.Sources[0].Packages[i].Id == target {
			fmt.Printf("You have %s installed in WinGet\n", p.Sources[0].Packages[i].Id)
			appIndex = i
			break

		}
	}
	if p.Sources[0].Packages[appIndex].Id != target {
		fmt.Printf("You don't have %s installed in WinGet\n\n", target)
		return false

	}
	return true
}

type Command struct {
	name string
	run  func(target string)
}

func main() {
	//-----------------------------//
	// commands definitions
	checkCommand := Command{
		name: "check",
		run:  checkPackages,
	}

	//-----------------------------//

	switch len(os.Args) {
	case 1:
		// show the help page

		fmt.Printf("\n - A package manager frontend for windows -\n")

		fmt.Printf("\nUsage: pato [command] [package]\n")
		fmt.Printf("\n%sAvailable commands:%s\n", Green, Reset)
		fmt.Printf("----------------------------------------------------\n")
		fmt.Printf("%scheck%s		See if a package is installed or not\n", Green, Reset)
		fmt.Printf("                       %spato check [package]%s\n", Yellow, Reset)
		fmt.Printf("----------------------------------------------------\n")
		return

	case 2:
		// Show a "package missing" error.

		fmt.Printf("\n%sERROR package missing%s\n", Red, Reset)

		fmt.Printf("\nUsage: pato [command] [package]\n")
		fmt.Printf("Type pato for more %sinfo%s\n", Yellow, Reset)
		return

	case 3:
		// Valid number of arguments.

		currentCommand := os.Args[1]
		target := os.Args[2]

		// Analyze the command-line arguments.
		analyzeArgs(checkCommand, currentCommand, target)

		return

	default:
		// too many arguments

		fmt.Printf("%sERROR: too many arguments%s\n", Red, Reset)

		fmt.Println("\nUsage: pato [command] [package]")
		return
	}

}

func analyzeArgs(command Command, currentCommand string, target string) {
	// Execute the command if the names match.
	if currentCommand == command.name {
		command.run(target)
	}
}

// This function creates the JSON files and searches for a target package.
// If it doesn't find the package in one package manager,
// it searches another package manager.
func checkPackages(target string) {
	createScoopJson()
	var scoop ScoopPackages
	scoop.load()
	if scoop.isInstalled(target) {
		return
	}

	createWingetJson()
	var winget WingetPackages
	winget.load()
	if winget.isInstalled(target) {
		return
	}
}

func jsonDataPath(segments ...string) string {
	home, err := os.UserHomeDir()
	must(err)

	// Ensure the data directory exists.
	err = os.MkdirAll(home+`\Pato\data`, 0700)

	// Build the full path inside the data directory.
	segments = append([]string{home, "Pato", "data"}, segments...)

	return filepath.Join(segments...)
}

// Creates scoop.json if it doesn't already exist.
func createScoopJson() {
	_, err := os.ReadFile(jsonDataPath("scoop.json"))
	if err == nil {
		return
	}

	fmt.Println("Creating Scoop JSON file...")

	cmd := exec.Command("cmd", "/C", "scoop export")

	output, err := cmd.Output()
	must(err)

	must(os.WriteFile(jsonDataPath("scoop.json"), output, 0644))
}

// Creates winget.json if it doesn't already exist.
func createWingetJson() {
	_, err := os.ReadFile(jsonDataPath("winget.json"))
	if err == nil {
		return
	}

	fmt.Println("Creating WinGet json file...")

	cmd := exec.Command("cmd", "/C", "winget export -o "+jsonDataPath("winget.json"))

	output, err := cmd.Output()
	must(err)

	must(os.WriteFile(jsonDataPath("scoop.json"), output, 0644))
}

func makeChocolateyXml() {
	cmd := exec.Command("cmd", "/C", "choco export -o choco.xml")

	_, err := cmd.Output()
	must(err)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
