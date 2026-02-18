package main

import (
	"github.com/alecthomas/kong"
	"github.com/vibelab/ytcli/internal/cmd"
)

var version = "0.1.0"

func main() {
	cli := cmd.CLI{
		Version: cmd.VersionFlag(version),
	}

	ctx := kong.Parse(&cli,
		kong.Name("yt"),
		kong.Description("YouTube CLI tool for content creators"),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
	)

	err := ctx.Run(&cmd.Context{})
	ctx.FatalIfErrorf(err)
}