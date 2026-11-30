package translation

import "github.com/spf13/cobra"

var TranslationCmd = &cobra.Command{
	Use:   "translation",
	Short: "Manage template translation files",
	Long:  "Manage template translation files (for preference category translations use `category translation`). Subcommands let you list, print one, pull to local files, push from local files (as drafts), and commit the drafts to live.",
	Example: `  suprsend translation list
  suprsend translation get candidate.es.json
  suprsend translation pull --dir ./suprsend/translations
  suprsend translation push --commit`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}
