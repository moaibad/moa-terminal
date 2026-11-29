//go:build windows

package shell

// candidates are tried in order: PowerShell 7 when installed, else the
// Windows PowerShell every Windows has. A device.json binary override for
// "pwsh" or "powershell" picks another one.
func candidates() []shellCandidate {
	return []shellCandidate{
		{"pwsh", []string{"-NoLogo"}},
		{"powershell", []string{"-NoLogo"}},
		{"cmd", nil},
	}
}
