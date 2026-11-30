package event

import "github.com/spf13/cobra"

var EventCmd = &cobra.Command{
	Use:   "event",
	Short: "Manage events",
	Long:  "Manage events. Subcommands let you list events, get a single event, pull event definitions to local files, and push event definitions (name, description, schema link) to a workspace. Events have no draft and live versions and there is no `event commit`: a push takes effect at once.",
	Example: `  suprsend event list --output json
  suprsend event get ORDER_RECEIVED
  suprsend event pull --dir ./suprsend/events
  suprsend event push --dir ./suprsend/events`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}
