package platform

// HardenerInterface defines the contract for our Security Tool.
// This interface allows us to write one code that works on both Windows and Linux.
type HardenerInterface interface {
	// 1. Audit Functions (Check status)
	CheckRegistry(keyPath, valueName string, expectedValue interface{}) (bool, error)
	CheckFilePermission(path, expectedMode string) (bool, error)
	RunCommand(cmd string, args []string, expectPattern string) (bool, error)

	// 2. Remediation Functions (Fix issues)
	SetRegistry(keyPath, valueName string, value interface{}) error
	SetFilePermission(path, mode string) error
	
	// 3. Helpers
	GetOSName() string
	EditConfigFile(path string, searchRegex string, replaceText string) error
}

// GetPlatform returns the correct implementation for the running OS.
// This is the "Factory Pattern" - standard in Enterprise Go.
func GetPlatform() HardenerInterface {
	return getPlatformInstance()
}