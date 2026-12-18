package server

import (
	"context"
	"sync"

	"github.com/Locker-Room-Tools/synod/internal/catalog"
	"github.com/Locker-Room-Tools/synod/internal/update"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Run serves the role catalog over stdio until the client disconnects.
func Run(path, version string, compact, defaultConfig bool) error {
	cache, interval, err := catalog.Open(path, compact)
	if err != nil {
		return err
	}
	description := "Read the configured roles and their ordered model preferences."
	if compact {
		description = "Read ordered role preferences. For rows use role_fields and preference_fields. choice_indices index choices from zero. Missing trailing fields are absent."
	}
	openWorld := false

	server := mcp.NewServer(&mcp.Implementation{Name: "synod", Version: version}, &mcp.ServerOptions{
		Instructions: "Before choosing a model for authorized delegation, call synod_roles once per session. Reuse the catalog until reload or restart. Respect explicit choices and client restrictions. Reading preferences never authorizes delegation.",
	})
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synod_roles",
		Description: description,
		InputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
		},
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:  true,
			OpenWorldHint: &openWorld,
		},
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		text, err := cache.Snapshot()
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, nil, nil
	})
	if update.IsStable(version) {
		if !defaultConfig {
			interval = 0
		}
		ctx, cancel := context.WithCancel(context.Background())
		var worker sync.WaitGroup
		worker.Go(func() { update.AtStartup(ctx, version, interval) })
		// Cancel downloads before waiting for maintenance to release local resources.
		defer worker.Wait()
		defer cancel()
	}
	return server.Run(context.Background(), &mcp.StdioTransport{})
}
