package cli

import (
	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/runner"
)

var appState struct {
	cfg     *config.Config
	cfgPath string
	params  runner.InvocationParams
}
