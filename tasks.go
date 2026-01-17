package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	bv       string = "0.1.0"
	reset    string = "\033[0m"
	green    string = "\033[32m"
	yellow   string = "\033[33m"
	red      string = "\033[41m"
	yellowbg string = "\033[43m"
	halt     string = "program halted "
	lack     string = "Insufficient arguments supplied -"
)

var (
	reader     = bufio.NewReader(os.Stdin)
	choice     string
	candidates []string
	extentions = []string{".jpeg", ".jpg", ".png", ".tiff"}
)

// Get user input via screen prompt
func solicit(prompt string) string {
	fmt.Print(prompt)
	response, _ := reader.ReadString('\n')
	return strings.TrimSpace(response)
}

// Run a terminal command using flags to customize the output
func execute(variation, task string, args ...string) []byte {
	osCmd := exec.Command(task, args...)
	switch variation {
	case "-e":
		osCmd.CombinedOutput()
	case "-c":
		both, _ := osCmd.CombinedOutput()
		return both
	case "-v":
		osCmd.Stdout = os.Stdout
		osCmd.Stderr = os.Stderr
		problem := osCmd.Run()
		inspect(problem)
	}
	return nil
}

// Check for errors, print the result if found
func inspect(problem error) {
	if problem != nil {
		fmt.Println(problem)
		return
	}
}

func compress(place string) {
	var candidate string
	err := filepath.Walk(place, func(path string, info os.FileInfo, err error) error {
		inspect(err)
		for _, ext := range extentions {
			if strings.Contains(path, ext) {
				candidate = strings.TrimSuffix(path, ext)
				candidates = append(candidates, candidate)
				execute("-e", "cwebp", "-q", "80", path, "-o", candidate+".webp", "-quiet")
			}
		}
		return nil
	})
	inspect(err)
}

func decompress(place string) {
	var candidate string
	err := filepath.Walk(place, func(path string, info os.FileInfo, err error) error {
		inspect(err)
		if strings.Contains(path, ".webp") {
			candidate = strings.TrimSuffix(path, ".webp")
			candidates = append(candidates, candidate)
			execute("-e", "dwebp", path, "-o", candidate+".png", "-quiet")
		}
		return nil
	})
	inspect(err)
}
