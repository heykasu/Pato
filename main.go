package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type ScoopPackages struct {
	Apps []struct {
		Name string `json:"Name"`
	} `json:"apps"`
}

func main() {
	makeScoopJson()

	var target string
	if len(os.Args) >= 2 {
		target = os.Args[1]

	} else if len(os.Args) == 1 {
		fmt.Println(`
There is no package name!
type: risuto <package>`)

		return
	}

	var p ScoopPackages
	p.loadJsonData()
	p.checkInstall(target)

}

func jsonDataPath(segments ...string) string {
	home, err := os.UserHomeDir()
	check(err)

	err = os.MkdirAll(home+`\AppData\Local\Risuto\data`, 0700)
	segments = append([]string{home, "AppData", "Local", "Risuto", "data"}, segments...)

	return filepath.Join(segments...)
}

func (p *ScoopPackages) checkInstall(target string) {
	var appIndex int
	for i := range p.Apps {
		if p.Apps[i].Name == target {
			fmt.Printf("You have %s installed in scoop\n", p.Apps[i].Name)
			appIndex = i
			break
		}
	}
	if p.Apps[appIndex].Name != target {
		fmt.Printf("You don't have %s installed in scoop\n", target)

	}
}

func (p *ScoopPackages) loadJsonData() {
	file, err := os.ReadFile(jsonDataPath("scoop.json"))
	check(err)
	err = json.Unmarshal(file, &p)
	check(err)
}

func makeScoopJson() {
	_, err := os.ReadFile(jsonDataPath("scoop.json"))
	if err != nil {
		fmt.Println("Creating scoop json...")
		cmd := exec.Command("cmd", "/C", "scoop export")

		output, err := cmd.Output()
		check(err)
		os.WriteFile(jsonDataPath("scoop.json"), output, 0644)
	} else {
		return
	}

}

func makeWingetJson() {
	cmd := exec.Command("cmd", "/C", "winget export -o winget.json")

	_, err := cmd.Output()
	check(err)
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
