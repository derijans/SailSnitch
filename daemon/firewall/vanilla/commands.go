// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// Commands runs the system tools that read and restore the firewall.
type Commands interface {
	Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error)
}

// SystemCommands runs the tools found in PATH. Their error output is not
// passed on, because iptables may quote rule text such as interface names.
type SystemCommands struct{}

// Run starts name with args, feeds it stdin and returns its standard output.
func (SystemCommands) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, error) {
	var stdout bytes.Buffer
	command := exec.CommandContext(ctx, name, args...)
	command.Stdin = bytes.NewReader(stdin)
	command.Stdout = &stdout
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("%s failed: %w", name, err)
	}
	return stdout.Bytes(), nil
}
