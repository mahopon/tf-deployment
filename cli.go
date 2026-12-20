package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const (
	projectName = "TF Deployment"
	version     = "1.0.0"
	moduleID    = "000"
	moduleDir   = "000-ecr"
)

func cli() {
	root := &cobra.Command{
		Use:           "tf-deployment",
		Short:         projectName,
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.AddCommand(
		terraformCommand("plan", "Terraform plan"),
		terraformCommand("show", "Show saved Terraform plan"),
		terraformCommand("deploy", "Terraform apply"),
		&cobra.Command{
			Use:   "version",
			Short: "Show version",
			Run: func(cmd *cobra.Command, _ []string) {
				fmt.Fprintf(cmd.OutOrStdout(), "%s v%s\n", projectName, version)
			},
		},
	)
	root.InitDefaultHelpFlag()
	if cmd, err := root.ExecuteC(); err != nil {
		fmt.Fprintln(root.ErrOrStderr(), err)
		if cmd == root {
			_ = root.Help()
		}
		os.Exit(1)
	}
}

func terraformCommand(name, description string) *cobra.Command {
	var module string
	var summary bool
	command := &cobra.Command{
		Use:                name + " (-m|--module) <module>",
		Short:              description,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			selectedModule := module
			if name == "show" {
				if !cmd.Flags().Changed("module") {
					return fmt.Errorf("please specify a module using -m")
				}
				if err := validateModule(selectedModule); err != nil {
					return err
				}
			} else {
				var err error
				selectedModule, err = parseModule(args)
				if err != nil {
					return err
				}
			}

			dir := filepath.Join("terraform", moduleDir)
			plan := "./" + selectedModule + "-plan.tfplan"
			stdout := cmd.OutOrStdout()
			if name == "show" {
				planPath := filepath.Join(dir, plan)
				if _, err := os.Stat(planPath); os.IsNotExist(err) {
					_, err := fmt.Fprintf(stdout, "No saved Terraform plan for module %s.\n", selectedModule)
					return err
				} else if err != nil {
					return fmt.Errorf("check saved Terraform plan: %w", err)
				}
				if summary {
					return summarizeTerraformPlan(cmd, dir, plan)
				}
				return runTerraform(cmd, dir, stdout, "show", plan)
			}
			if err := runTerraform(cmd, dir, stdout, "init", "-reconfigure", "-upgrade"); err != nil {
				return err
			}
			if name == "deploy" {
				return runTerraform(cmd, dir, stdout, "apply", "-auto-approve", plan)
			}
			if err := runTerraform(cmd, dir, io.Discard, "plan", "-out="+plan); err != nil {
				return err
			}
			return summarizeTerraformPlan(cmd, dir, plan)
		},
	}
	if name == "show" {
		command.DisableFlagParsing = false
		command.Args = cobra.NoArgs
		command.Flags().StringVarP(&module, "module", "m", "", "Terraform module ID")
		command.Flags().BoolVar(&summary, "summary", false, "Summarize the saved Terraform plan")
	}
	return command
}

func parseModule(args []string) (string, error) {
	if len(args) == 0 {
		return "", fmt.Errorf("please specify a module using -m")
	}
	for len(args) > 0 {
		option := args[0]
		if option != "-m" && option != "--module" {
			return "", fmt.Errorf("unknown option: %s", option)
		}
		if len(args) < 2 || strings.HasPrefix(args[1], "-") {
			return "", fmt.Errorf("option %s requires an argument", option)
		}
		if err := validateModule(args[1]); err != nil {
			return "", err
		}
		args = args[2:]
	}
	return moduleID, nil
}

func validateModule(module string) error {
	if module != moduleID {
		return fmt.Errorf("invalid module %q. Available modules: %s", module, moduleID)
	}
	return nil
}

func summarizeTerraformPlan(cmd *cobra.Command, dir, plan string) error {
	var planJSON bytes.Buffer
	if err := runTerraform(cmd, dir, &planJSON, "show", "-json", plan); err != nil {
		return err
	}
	if err := writePlanSummary(cmd.OutOrStdout(), planJSON.Bytes()); err != nil {
		return fmt.Errorf("summarize Terraform plan: %w", err)
	}
	return nil
}

func runTerraform(cmd *cobra.Command, dir string, stdout io.Writer, args ...string) error {
	terraform := exec.CommandContext(cmd.Context(), "terraform", args...)
	terraform.Dir = dir
	terraform.Stdin = cmd.InOrStdin()
	terraform.Stdout = stdout
	terraform.Stderr = cmd.ErrOrStderr()
	if err := terraform.Run(); err != nil {
		return fmt.Errorf("terraform %s in %s: %w", args[0], dir, err)
	}
	return nil
}
