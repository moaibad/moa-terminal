package opencode

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"moa/core/launcher"
)

var sessionIDRe = regexp.MustCompile(`^ses_[A-Za-z0-9]+$`)

// DeleteHistory uses opencode's own `session delete`, so its database stays
// consistent.
func (p *Provider) DeleteHistory(ctx context.Context, projectDir, id string) error {
	if !sessionIDRe.MatchString(id) {
		return fmt.Errorf("invalid session id")
	}
	bin, err := p.deps.Resolve("opencode")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	dir := projectDir
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		dir, _ = os.UserHomeDir()
	}
	cmd := launcher.Exec(ctx, bin, []string{"session", "delete", id}, p.deps.Env(), dir)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("opencode session delete: %v %s", err, strings.TrimSpace(errb.String()))
	}
	return nil
}
