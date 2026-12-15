//go:build windows

package execx

import (
	"os/exec"
	"time"
)

func configureCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 2 * time.Second
}
