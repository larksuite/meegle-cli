// Copyright (c) 2026 Lark Technologies Pte. Ltd.
// SPDX-License-Identifier: MIT

package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/larksuite/meegle-cli/internal/products/meegle"
	"github.com/larksuite/meegle-cli/internal/products/meegle/types"
)

type InspectCommandProvider func(context.Context) []types.MappedCommand

func NewInspectCmd(mappedCommands []types.MappedCommand) *cobra.Command {
	return NewInspectCmdWithProvider(func(context.Context) []types.MappedCommand {
		return mappedCommands
	})
}

func NewInspectCmdWithProvider(provider InspectCommandProvider) *cobra.Command {
	if provider == nil {
		provider = func(context.Context) []types.MappedCommand { return nil }
	}
	return NewInspectCmdWithResolver(func(ctx context.Context) ([]types.MappedCommand, error) {
		return provider(ctx), nil
	})
}

// NewInspectCmdWithResolver reports configuration errors during command lookup.
func NewInspectCmdWithResolver(resolve func(context.Context) ([]types.MappedCommand, error)) *cobra.Command {
	return NewInspectCmdWithCommands(func(ctx context.Context) ([]meegle.InspectCommand, error) {
		mapped, err := resolve(ctx)
		if err != nil {
			return nil, err
		}
		commands := make([]meegle.InspectCommand, 0, len(mapped))
		for _, command := range mapped {
			commands = append(commands, meegle.InspectCommand{MappedCommand: command})
		}
		return commands, nil
	})
}

// NewInspectCmdWithCommands resolves registered command definitions on execution.
func NewInspectCmdWithCommands(resolve func(context.Context) ([]meegle.InspectCommand, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "inspect [command]",
		Short: "Show parameter details for a command (e.g. inspect workitem.create)",
		RunE: func(cmd *cobra.Command, args []string) error {
			commands, err := resolve(cmd.Context())
			if err != nil {
				return err
			}
			if len(args) == 0 {
				return inspectListAll(commands)
			}
			return inspectSingle(commands, strings.Join(args, " "))
		},
	}
}

// inspectListAll lists all registered commands grouped by resource.
func inspectListAll(commands []meegle.InspectCommand) error {
	if len(commands) == 0 {
		fmt.Println("No commands available (not connected to server or cache is empty)")
		return nil
	}

	// Collect resources in order of first appearance
	var order []string
	groups := make(map[string][]int)
	for i, c := range commands {
		if _, exists := groups[c.Resource]; !exists {
			order = append(order, c.Resource)
		}
		groups[c.Resource] = append(groups[c.Resource], i)
	}

	// Compute max method name width for alignment
	maxWidth := 0
	for _, c := range commands {
		if len(c.Method) > maxWidth {
			maxWidth = len(c.Method)
		}
	}

	for i, resource := range order {
		if i > 0 {
			fmt.Println()
		}
		fmt.Println(resource)
		for _, idx := range groups[resource] {
			c := commands[idx]
			fmt.Printf("  %-*s  %s\n", maxWidth, c.Method, c.Description)
		}
	}
	return nil
}

// inspectSingle shows detailed parameter info for a single command.
func inspectSingle(commands []meegle.InspectCommand, name string) error {
	resource, method, dotted := strings.Cut(name, ".")
	if !dotted {
		resource, method, _ = strings.Cut(name, " ")
	}

	for _, c := range commands {
		if c.Resource == resource && c.Method == method {
			return printCommandDetail(c)
		}
	}

	return fmt.Errorf("command not found: %s\nRun meegle inspect to see all available commands", name)
}

// formatParamTypeLabel returns a human-readable type label for a parameter.
func formatParamTypeLabel(p types.ToolParameter) string {
	if p.Type == "array" && p.Items != nil && p.Items.Type != "" {
		return p.Items.Type + "[]"
	}
	return p.Type
}

// printCommandDetail displays detailed parameter information for a single command.
func printCommandDetail(cmd meegle.InspectCommand) error {
	type paramInfo struct {
		flag     string
		typeStr  string
		required bool
		desc     string
	}

	var params []paramInfo
	for _, p := range cmd.Parameters {
		if p.Name == "url" {
			continue
		}
		params = append(params, paramInfo{
			flag:     "--" + strings.ReplaceAll(p.Name, "_", "-"),
			typeStr:  formatParamTypeLabel(p),
			required: p.Required,
			desc:     p.Description,
		})
	}

	if cmd.HasFields {
		params = append(params, paramInfo{
			flag:    "--set",
			typeStr: "key=value",
			desc:    "Set a field as key=value (repeatable, value supports JSON)",
		})
	}

	params = append(params, paramInfo{
		flag:    "--params",
		typeStr: "json",
		desc:    "Full JSON parameters (--set and flags override matching fields)",
	})

	// Print header
	fmt.Printf("\n  meegle %s %s\n", cmd.Resource, cmd.Method)
	fmt.Printf("  %s\n\n", cmd.Description)

	if len(cmd.Args) > 0 {
		fmt.Println("  Positional arguments:")
		for _, arg := range cmd.Args {
			label := "<" + arg.Name + ">"
			if !arg.Required {
				label = "[" + arg.Name + "]"
			}
			if arg.Variadic {
				label += "..."
			}
			fmt.Printf("    %s\n", label)
			if arg.Description != "" {
				fmt.Printf("      %s\n", arg.Description)
			}
		}
		fmt.Println()
	}

	// Split required / optional
	var required, optional []paramInfo
	for _, p := range params {
		if p.required {
			required = append(required, p)
		} else {
			optional = append(optional, p)
		}
	}

	if len(required) > 0 {
		fmt.Println("  Required parameters:")
		for _, p := range required {
			fmt.Printf("    %s <%s>\n", p.flag, p.typeStr)
			if p.desc != "" {
				fmt.Printf("      %s\n", p.desc)
			}
		}
		fmt.Println()
	}

	if len(optional) > 0 {
		fmt.Println("  Optional parameters:")
		for _, p := range optional {
			fmt.Printf("    %s <%s>\n", p.flag, p.typeStr)
			if p.desc != "" {
				fmt.Printf("      %s\n", p.desc)
			}
		}
		fmt.Println()
	}

	return nil
}
