package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMainAppExposesOperationalCommands(t *testing.T) {
	app := NewMainApp()
	assert.Equal(t, "backend", app.Name)
	assert.Equal(t, "web", app.DefaultCommand)
	commands := make(map[string]bool)
	for _, command := range app.Commands {
		commands[command.Name] = true
	}
	assert.Equal(t, map[string]bool{"web": true, "migrate": true, "healthcheck": true}, commands)
}
