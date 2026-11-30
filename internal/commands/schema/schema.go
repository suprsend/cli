package schema

import "github.com/spf13/cobra"

var SchemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Manage trigger payload schemas",
	Long:  `Manage trigger payload schemas. Schemas define the JSON structure for workflow and event trigger payloads. Subcommands let you list, print one, pull to local files, push from local files (as drafts), and commit a draft to live.`,
	Example: `  suprsend schema list
  suprsend schema get order-placed
  suprsend schema pull --dir ./suprsend/schemas
  suprsend schema push order-placed --commit`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}
