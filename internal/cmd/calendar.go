package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var calendarCmd = &cobra.Command{
	Use:   "calendar",
	Short: "Manage Proton Calendar",
}

var calendarListCmd = &cobra.Command{
	Use:   "list",
	Short: "List calendars",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar list: not yet implemented\n")
		return nil
	},
}

var calendarEventsCmd = &cobra.Command{
	Use:   "events",
	Short: "List calendar events",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar events: not yet implemented\n")
		return nil
	},
}

var calendarGetCmd = &cobra.Command{
	Use:   "get <calendarID> <eventID>",
	Short: "Get a single event",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar get: not yet implemented\n")
		return nil
	},
}

var calendarSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search calendar events",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar search: not yet implemented\n")
		return nil
	},
}

var calendarCreateCmd = &cobra.Command{
	Use:   "create <calendarID>",
	Short: "Create a calendar event",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar create: not yet implemented\n")
		return nil
	},
}

var calendarUpdateCmd = &cobra.Command{
	Use:   "update <calendarID> <eventID>",
	Short: "Update a calendar event",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar update: not yet implemented\n")
		return nil
	},
}

var calendarDeleteCmd = &cobra.Command{
	Use:   "delete <calendarID> <eventID>",
	Short: "Delete a calendar event",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "calendar delete: not yet implemented\n")
		return nil
	},
}

func init() {
	// Events flags.
	ef := calendarEventsCmd.Flags()
	ef.Bool("today", false, "show today's events")
	ef.Bool("tomorrow", false, "show tomorrow's events")
	ef.Bool("week", false, "show this week's events")
	ef.Int("days", 0, "show events for the next N days")
	ef.String("from", "", "start date (YYYY-MM-DD or RFC3339)")
	ef.String("to", "", "end date (YYYY-MM-DD or RFC3339)")
	ef.String("calendar", "", "filter by calendar ID")
	ef.Bool("all", false, "show events from all calendars")

	// Search flags.
	calendarSearchCmd.Flags().Int("days", 30, "search window in days")

	// Create flags.
	cf := calendarCreateCmd.Flags()
	cf.String("summary", "", "event title")
	cf.String("from", "", "start time (RFC3339 or YYYY-MM-DD)")
	cf.String("to", "", "end time (RFC3339 or YYYY-MM-DD)")
	cf.String("location", "", "event location")
	cf.String("description", "", "event description")
	cf.Bool("all-day", false, "create an all-day event")

	// Update flags.
	uf := calendarUpdateCmd.Flags()
	uf.String("summary", "", "new event title")
	uf.String("from", "", "new start time")
	uf.String("to", "", "new end time")
	uf.String("location", "", "new location")
	uf.String("description", "", "new description")

	// Delete flags.
	calendarDeleteCmd.Flags().Bool("force", false, "skip confirmation")

	calendarCmd.AddCommand(calendarListCmd)
	calendarCmd.AddCommand(calendarEventsCmd)
	calendarCmd.AddCommand(calendarGetCmd)
	calendarCmd.AddCommand(calendarSearchCmd)
	calendarCmd.AddCommand(calendarCreateCmd)
	calendarCmd.AddCommand(calendarUpdateCmd)
	calendarCmd.AddCommand(calendarDeleteCmd)

	rootCmd.AddCommand(calendarCmd)
}
