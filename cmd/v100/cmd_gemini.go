package main

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

func geminiCmd() *cobra.Command {
	var model string
	cmd := &cobra.Command{
		Use:   "gemini",
		Short: "Open Antigravity CLI with your Google subscription",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			args := []string{"--sandbox"}
			if model != "" {
				args = append(args, "--model", model)
			}
			return runAntigravity(cmd, args...)
		},
	}
	cmd.Flags().StringVar(&model, "model", "", "Antigravity model ID (see v100 gemini models)")
	cmd.AddCommand(&cobra.Command{
		Use: "models", Short: "List Gemini models available to your Google account", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAntigravity(cmd, "models")
		},
	})
	return cmd
}

func runAntigravity(cmd *cobra.Command, args ...string) error {
	path, err := exec.LookPath("agy")
	if err != nil {
		return fmt.Errorf("gemini: Antigravity CLI (agy) is required: %w", err)
	}
	child := exec.CommandContext(cmd.Context(), path, args...)
	child.Stdin, child.Stdout, child.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	if err := child.Run(); err != nil {
		return fmt.Errorf("gemini: Antigravity CLI: %w", err)
	}
	return nil
}
