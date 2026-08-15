package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// Global flag values.
var (
	flagAccount        string
	flagJSON           bool
	flagPlain          bool
	flagForce          bool
	flagNoInput        bool
	flagVerbose        bool
	flagEnableCommands string
)

var rootCmd = &cobra.Command{
	Use:   "ptn",
	Short: "Proton Suite in your terminal",
	Long:  "Unofficial CLI for Proton Mail & Calendar. Designed for automation, scripting, and AI agents.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		applyEnvDefaults()

		if flagEnableCommands != "" {
			return enforceCommandAllowlist(cmd)
		}
		return nil
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagAccount, "account", "", "account email or alias (env: PTN_ACCOUNT)")
	pf.BoolVar(&flagJSON, "json", false, "JSON output (env: PTN_JSON)")
	pf.BoolVar(&flagPlain, "plain", false, "plain TSV output (env: PTN_PLAIN)")
	pf.BoolVar(&flagForce, "force", false, "skip confirmations")
	pf.BoolVar(&flagNoInput, "no-input", false, "never prompt, fail instead")
	pf.BoolVar(&flagVerbose, "verbose", false, "enable debug logging")
	pf.StringVar(&flagEnableCommands, "enable-commands", "", "comma-separated command allowlist (env: PTN_ENABLE_COMMANDS)")
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// applyEnvDefaults reads PTN_* environment variables for flags not explicitly set.
func applyEnvDefaults() {
	if flagAccount == "" {
		flagAccount = os.Getenv("PTN_ACCOUNT")
	}
	if !flagJSON {
		flagJSON = envBool("PTN_JSON")
	}
	if !flagPlain {
		flagPlain = envBool("PTN_PLAIN")
	}
	if flagEnableCommands == "" {
		flagEnableCommands = os.Getenv("PTN_ENABLE_COMMANDS")
	}
}

func envBool(key string) bool {
	v := strings.ToLower(os.Getenv(key))
	return v == "1" || v == "true"
}

// enforceCommandAllowlist rejects commands not in the allowlist.
func enforceCommandAllowlist(cmd *cobra.Command) error {
	allowed := strings.Split(flagEnableCommands, ",")
	allowSet := make(map[string]struct{}, len(allowed))
	for _, a := range allowed {
		a = strings.TrimSpace(a)
		if a != "" {
			allowSet[a] = struct{}{}
		}
	}

	// Walk up to find the top-level subcommand name.
	root := cmd.Root()
	target := cmd
	for target.Parent() != nil && target.Parent() != root {
		target = target.Parent()
	}

	name := target.Name()
	if target == root {
		// Root command itself (e.g. --help) is always allowed.
		return nil
	}

	if _, ok := allowSet[name]; !ok {
		return fmt.Errorf("command %q not allowed (allowed: %s)", name, flagEnableCommands)
	}
	return nil
}
