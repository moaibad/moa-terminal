package config

import "regexp"

var envRef = regexp.MustCompile(`\$\{env:([A-Za-z_][A-Za-z0-9_]*)\}`)

// ExpandEnv replaces ${env:NAME} so secrets stay in the environment, never in
// config files that may be synced to git.
func ExpandEnv(s string, lookup func(string) string) string {
	if lookup == nil {
		return s
	}
	return envRef.ReplaceAllStringFunc(s, func(m string) string {
		return lookup(envRef.FindStringSubmatch(m)[1])
	})
}
