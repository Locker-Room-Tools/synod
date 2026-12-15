package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The release build sets version with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	args := os.Args[1:]
	action := serve
	name := "synod"
	if len(args) > 0 {
		switch args[0] {
		case "reload":
			args = args[1:]
			action = reload
			name = "synod reload"
		case "version", "update", "cleanup":
			if len(args) != 1 {
				fmt.Fprintf(os.Stderr, "usage: synod %s\n", args[0])
				os.Exit(2)
			}
			if err := maintain(args[0]); err != nil {
				fmt.Fprintf(os.Stderr, "synod %s: %v\n", args[0], err)
				os.Exit(1)
			}
			return
		}
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [--config <path>]\n", name)
		if name == "synod" {
			fmt.Fprintln(os.Stderr, "Commands: reload [--config <path>], version, update, cleanup")
		}
		flags.PrintDefaults()
	}
	config := flags.String("config", "", "TOML configuration path (default ~/.config/synod/synod.toml)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		os.Exit(2)
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "synod: unexpected positional arguments (use --config <path>)")
		os.Exit(2)
	}
	if flags.NFlag() == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "synod: find home directory for the default configuration: %v (use --config <path>)\n", err)
			os.Exit(1)
		}
		*config = filepath.Join(home, ".config", "synod", "synod.toml")
	}

	if err := action(*config); err != nil {
		fmt.Fprintf(os.Stderr, "synod: %v\n", err)
		os.Exit(1)
	}
}

func serve(path string) error {
	// An existing marker predates this process; startup always reads the selected file.
	marker, _ := readReloadMarker(path + reloadSuffix)
	text, err := loadSnapshot(path, nil)
	if err != nil {
		return err
	}
	cache := catalogCache{path: path, text: text, marker: marker}
	openWorld := false

	server := mcp.NewServer(&mcp.Implementation{Name: "synod", Version: version}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synod_roles",
		Description: "Read the configured roles and their ordered model preferences.",
		InputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
		},
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:  true,
			OpenWorldHint: &openWorld,
		},
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		text, err := cache.snapshot()
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, nil, nil
	})
	return server.Run(context.Background(), &mcp.StdioTransport{})
}
