package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

func main() {
	if !isRunningAsAdmin() {
		if err := relaunchAsAdmin(); err != nil {
			log.Fatalf("Failed to relaunch with administrator privileges: %v", err)
		}
		os.Exit(0)
	}

	if err := runApp(); err != nil {
		log.Fatal(err)
	}
}

func isRunningAsAdmin() bool {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

func relaunchAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Escape single quotes in the path for PowerShell
	exe = strings.ReplaceAll(exe, "'", "''")
	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Start-Process -FilePath '%s' -Verb RunAs`, exe))
	return cmd.Start()
}
