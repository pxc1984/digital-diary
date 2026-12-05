package cmd

import "github.com/urfave/cli/v3"

func NewMainApp() *cli.Command {
	return &cli.Command{
		Name:           "backend",
		Usage:          "Digital diary REST API server",
		Commands:       []*cli.Command{cmdWeb(), cmdMigrate(), cmdHealthcheck()},
		DefaultCommand: "web",
	}
}
