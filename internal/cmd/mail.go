package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var mailCmd = &cobra.Command{
	Use:   "mail",
	Short: "Manage Proton Mail",
}

var mailSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search messages",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail search: not yet implemented\n")
		return nil
	},
}

var mailGetCmd = &cobra.Command{
	Use:   "get <messageID>",
	Short: "Read a message",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail get: not yet implemented\n")
		return nil
	},
}

var mailSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a message",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail send: not yet implemented\n")
		return nil
	},
}

var mailLabelsCmd = &cobra.Command{
	Use:   "labels",
	Short: "Manage mail labels",
}

var mailLabelsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List labels and folders",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail labels list: not yet implemented\n")
		return nil
	},
}

var mailLabelCmd = &cobra.Command{
	Use:   "label <messageID>",
	Short: "Modify labels on a message",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail label: not yet implemented\n")
		return nil
	},
}

var mailReadCmd = &cobra.Command{
	Use:   "read <messageID>",
	Short: "Mark a message as read",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail read: not yet implemented\n")
		return nil
	},
}

var mailUnreadCmd = &cobra.Command{
	Use:   "unread <messageID>",
	Short: "Mark a message as unread",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "mail unread: not yet implemented\n")
		return nil
	},
}

func init() {
	// Search flags.
	mailSearchCmd.Flags().Int("max", 50, "maximum results")

	// Send flags.
	sf := mailSendCmd.Flags()
	sf.StringSlice("to", nil, "recipient email(s)")
	sf.String("subject", "", "message subject")
	sf.String("body", "", "message body")
	sf.String("body-file", "", "read body from file (use - for stdin)")

	// Label flags.
	mailLabelCmd.Flags().StringSlice("add", nil, "labels to add")
	mailLabelCmd.Flags().StringSlice("remove", nil, "labels to remove")

	mailLabelsCmd.AddCommand(mailLabelsListCmd)

	mailCmd.AddCommand(mailSearchCmd)
	mailCmd.AddCommand(mailGetCmd)
	mailCmd.AddCommand(mailSendCmd)
	mailCmd.AddCommand(mailLabelsCmd)
	mailCmd.AddCommand(mailLabelCmd)
	mailCmd.AddCommand(mailReadCmd)
	mailCmd.AddCommand(mailUnreadCmd)

	rootCmd.AddCommand(mailCmd)
}
