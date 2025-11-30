//go:build linux

package platform

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type LinuxHardener struct{}

func getPlatformInstance() HardenerInterface {
	return &LinuxHardener{}
}

func (l *LinuxHardener) GetOSName() string {
	return "linux"
}

// 1. Check Registry -> NOT USED on Linux (Return False/Nil)
func (l *LinuxHardener) CheckRegistry(key, val string, exp interface{}) (bool, error) {
	return false, nil
}
func (l *LinuxHardener) SetRegistry(k, v string, val interface{}) error {
	return nil
}

// 2. Check File Permission (e.g., /etc/shadow must be 0000)
func (l *LinuxHardener) CheckFilePermission(path string, expectedMode string) (bool, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil // File missing is usually a fail for system files
	}
	if err != nil {
		return false, err
	}

	// Get current mode (e.g., 0644)
	// We mask with 0777 to get just the permission bits
	mode := info.Mode().Perm()
	currentOctal := fmt.Sprintf("%04o", mode)

	// Compare with expected (e.g. "0600")
	// Note: We might need logic for "0600 or stricter", but for now strict match
	if currentOctal == expectedMode {
		return true, nil
	}
	return false, nil
}

// 3. Set File Permission (Remediation)
func (l *LinuxHardener) SetFilePermission(path string, modeStr string) error {
	// Parse octal string "0644" to int
	modeInt, err := strconv.ParseUint(modeStr, 8, 32)
	if err != nil {
		return fmt.Errorf("invalid octal mode: %v", err)
	}

	return os.Chmod(path, os.FileMode(modeInt))
}

// 4. Run Command (e.g., systemctl is-active)
func (l *LinuxHardener) RunCommand(cmdStr string, args []string, expectPattern string) (bool, error) {
	cmd := exec.Command(cmdStr, args...)
	output, err := cmd.CombinedOutput()
	
	// Some check commands (like grep) return exit code 1 if not found.
	// We shouldn't treat that as a crash, just a boolean result.
	if err != nil {
		// If it's a grep command, exit 1 just means "not found"
		if cmdStr == "grep" {
			return false, nil
		}
		// For others, it might be a real error
		// fmt.Printf("Cmd error: %v\n", err) 
	}

	outStr := strings.TrimSpace(string(output))
	if expectPattern == "" {
		return err == nil, nil // Just checking if it runs successfully
	}

	if strings.Contains(outStr, expectPattern) {
		return true, nil
	}
	return false, nil
}

// 5. Special Text Editor (Required for Annexure B Configs)
// This isn't in the Interface yet, but we will call it via "ApplyFix" logic
func (l *LinuxHardener) EditConfigFile(path string, searchRegex string, replaceText string) error {
	// Read file
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}

	text := string(content)
	re := regexp.MustCompile("(?m)" + searchRegex) // Multiline mode

	newText := ""
	if re.MatchString(text) {
		// Replace existing line
		newText = re.ReplaceAllString(text, replaceText)
	} else {
		// Append if not found (Be careful with this, but needed for some settings)
		if strings.HasSuffix(text, "\n") {
			newText = text + replaceText + "\n"
		} else {
			newText = text + "\n" + replaceText + "\n"
		}
	}

	// Write back
	return ioutil.WriteFile(path, []byte(newText), 0644)
}