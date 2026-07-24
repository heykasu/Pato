package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	Red   = "\033[31m"
	Green = "\033[32m"
	Reset = "\033[0m"
)

// Package Manager Implementation structure
// 1. main struct (example: ScoopPackages)
// 2. function to create the file
// 3. method loadJsonData/loadXmlData
// 4. method checkInstall

type ScoopPackages struct {
	Apps []struct {
		Name string `json:"Name"`
	} `json:"apps"`
}

func (p *ScoopPackages) loadJsonData() {
	file, err := os.ReadFile(jsonDataPath("scoop.json"))
	check(err)
	err = json.Unmarshal(file, &p)
	check(err)
}

func (p *ScoopPackages) checkInstall(target string) bool {
	var appIndex int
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

type WingetPackages struct {
	Sources []struct {
		Packages []struct {
			Id    string `json:"PackageIdentifier"`
			Alias []string
		} `json:"Packages"`
	} `json:"Sources"`
}

func (p *WingetPackages) loadJsonData() {
	file, err := os.ReadFile(jsonDataPath("winget.json"))
	check(err)
	err = json.Unmarshal(file, &p)
	check(err)
}

func (p *WingetPackages) checkInstall(target string) bool {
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

type commands struct {
	name     string
	function func(target string)
}

func main() {
	check := commands{
		name:     "check",
		function: checkPackages,
	}

	switch len(os.Args) {
	case 1:
		// show help
		fmt.Printf(`
 - A package manager frontend for windows -

Usage: pato [command] [package]

%sAvailable commands:%s
----------------------------------------------------
%scheck%s		See if a package is installed or not
                    pato check [package]
----------------------------------------------------
`, Green, Reset, Green, Reset)
		return

	case 2:
		// show package missing
		fmt.Printf(`%sERROR package missing%s

Usage: pato [command] [package]
Type pato for more info
`, Red, Reset)
		return

	case 3:
		// enough arguments
		currentCommand := os.Args[1]
		target := os.Args[2]

		analizeArgs(check, currentCommand, target)
		return

	default:
		// too many arguments
		fmt.Printf("%sERROR: too many arguments%s\n", Red, Reset)
		fmt.Println("\nUsage: pato [command] [package]")
		return
	}

}

func analizeArgs(command commands, currentcommand string, target string) {
	if currentcommand == command.name {
		command.function(target)
	}
}

func checkPackages(target string) {
	makeScoopJson()
	var scoop ScoopPackages
	scoop.loadJsonData()
	if scoop.checkInstall(target) == true {
		return
	}

	makeWingetJson()
	var winget WingetPackages
	winget.loadJsonData()
	if winget.checkInstall(target) == true {
		return
	}
}

func jsonDataPath(segments ...string) string {
	home, err := os.UserHomeDir()
	check(err)

	err = os.MkdirAll(home+`\Pato\data`, 0700)
	segments = append([]string{home, "Pato", "data"}, segments...)

	return filepath.Join(segments...)
}

func makeScoopJson() {
	_, err := os.ReadFile(jsonDataPath("scoop.json"))
	if err != nil {
		fmt.Println("Creating Scoop json file...")
		cmd := exec.Command("cmd", "/C", "scoop export")

		output, err := cmd.Output()
		check(err)
		os.WriteFile(jsonDataPath("scoop.json"), output, 0644)
	} else {
		return
	}

}

func makeWingetJson() {
	_, err := os.ReadFile(jsonDataPath("winget.json"))
	if err != nil {
		fmt.Println("Creating WinGet json file...")
		cmd := exec.Command("cmd", "/C", "winget export -o "+jsonDataPath("winget.json"))

		_, err := cmd.Output()
		check(err)
	} else {
		return
	}
}

func makeChocolateyXml() {
	cmd := exec.Command("cmd", "/C", "choco export -o choco.xml")

	_, err := cmd.Output()
	check(err)
}

func check(err error) error {
	if err != nil {
		panic(err)
	}
	return nil
}
