package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

// NRPTRule represents a single NRPT rule.
type NRPTRule struct {
	Name        string // Rule GUID identifier (used for deletion)
	Namespace   string // DNS suffix, e.g. ".corp.example.com"
	NameServers string // DNS servers, semicolon-separated
	Comment     string // Optional description
}

// psRuleFlat is used for JSON parsing of the flattened PowerShell output.
// All fields are plain strings — arrays are pre-joined by PowerShell.
type psRuleFlat struct {
	Name        string `json:"Name"`
	Namespace   string `json:"Namespace"`
	NameServers string `json:"NameServers"`
	Comment     string `json:"Comment"`
}

// psFlatCmd is the PowerShell snippet that converts CIM objects into simple
// flat PSCustomObjects before JSON serialization, avoiding CIM nesting issues.
const psFlatCmd = `@(Get-DnsClientNrptRule) | ForEach-Object {` +
	` [PSCustomObject]@{` +
	` Name=[string]$_.Name;` +
	` Namespace=([string[]]$_.Namespace -join ', ');` +
	` NameServers=([string[]]$_.NameServers -join '; ');` +
	` Comment=[string]$_.Comment` +
	` }` +
	` } | ConvertTo-Json`

// ListRules returns all NRPT rules via PowerShell.
func ListRules() ([]NRPTRule, error) {
	cmd := psCommand(psFlatCmd)

	out, err := cmd.Output()
	if err != nil {
		// Empty output when no rules exist is not an error.
		if len(strings.TrimSpace(string(out))) == 0 {
			return []NRPTRule{}, nil
		}
		return nil, fmt.Errorf("PowerShell error: %w", err)
	}

	output := strings.TrimSpace(string(out))
	if output == "" || output == "null" || output == "[]" {
		return []NRPTRule{}, nil
	}

	// PowerShell omits the array wrapper when there is only one rule.
	var flatRules []psRuleFlat
	if err := json.Unmarshal([]byte(output), &flatRules); err != nil {
		var single psRuleFlat
		if err2 := json.Unmarshal([]byte(output), &single); err2 != nil {
			return nil, fmt.Errorf("failed to parse PowerShell response: %w", err)
		}
		flatRules = []psRuleFlat{single}
	}

	rules := make([]NRPTRule, 0, len(flatRules))
	for _, r := range flatRules {
		rules = append(rules, NRPTRule{
			Name:        r.Name,
			Namespace:   r.Namespace,
			NameServers: r.NameServers,
			Comment:     r.Comment,
		})
	}

	return rules, nil
}

// AddRule creates a new NRPT rule via PowerShell.
// namespace   — DNS suffix (e.g. ".corp.example.com")
// nameServers — DNS server addresses, comma- or semicolon-separated
// comment     — optional description
func AddRule(namespace, nameServers, comment string) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}
	if nameServers == "" {
		return fmt.Errorf("at least one DNS server must be specified")
	}

	// PowerShell expects servers separated by commas.
	servers := strings.ReplaceAll(nameServers, ";", ",")

	psCmd := fmt.Sprintf(
		`Add-DnsClientNrptRule -Namespace "%s" -NameServers "%s"`,
		escapePS(namespace), escapePS(servers),
	)
	if comment != "" {
		psCmd += fmt.Sprintf(` -Comment "%s"`, escapePS(comment))
	}

	cmd := psCommand(psCmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add rule: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DeleteRule removes an NRPT rule by its name (GUID) via PowerShell.
func DeleteRule(name string) error {
	if name == "" {
		return fmt.Errorf("rule name cannot be empty")
	}

	psCmd := fmt.Sprintf(`Remove-DnsClientNrptRule -Name "%s" -Force`, escapePS(name))
	cmd := psCommand(psCmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to delete rule: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// psCommand creates a hidden PowerShell process so no console window appears.
func psCommand(script string) *exec.Cmd {
	cmd := exec.Command("powershell", "-NonInteractive", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

// escapePS escapes a string for embedding inside a PowerShell double-quoted string.
func escapePS(s string) string {
	return strings.ReplaceAll(s, `"`, `""`)
}
