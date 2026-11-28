package nixtool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// CheckNames lists the flake's checks for system.
func CheckNames(ctx context.Context, system string) ([]string, error) {
	output, err := exec.CommandContext(ctx, "nix", "eval", "--json",
		".#checks."+system, "--apply", "builtins.attrNames").Output()
	if err != nil {
		return nil, fmt.Errorf("nixtool: listing checks: %w", err)
	}
	var names []string
	if err := json.Unmarshal(output, &names); err != nil {
		return nil, fmt.Errorf("nixtool: listing checks: %w", err)
	}
	return names, nil
}

// Build builds attrs, streaming the logs to w.
func Build(ctx context.Context, w io.Writer, attrs ...string) error {
	cmd := exec.CommandContext(ctx, "nix", append([]string{"build", "--no-link", "-L"}, attrs...)...)
	cmd.Stdout, cmd.Stderr = w, w
	return cmd.Run()
}
