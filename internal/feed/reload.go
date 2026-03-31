package feed

import (
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
)

// ReloadNginx executes the configured reload command.
func ReloadNginx(command string, logger *slog.Logger) error {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return nil
	}

	logger.Info("reloading nginx", "command", command)

	cmd := exec.Command(parts[0], parts[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("reload nginx: %s: %w", strings.TrimSpace(string(output)), err)
	}

	logger.Info("nginx reloaded successfully")
	return nil
}
