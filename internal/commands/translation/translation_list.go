package translation

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
)

var translationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the template translation files in a workspace",
	Long:  "List the template translation files in a workspace: all of them unless --limit is given. Returns translation file names and metadata. Use --mode to switch between draft and live versions.",
	Example: `  # List all translations (live mode)
  suprsend translation list

  # List draft translations
  suprsend translation list --mode draft

  # List with JSON output
  suprsend translation list --output json`,
	Annotations: map[string]string{
		"skills:tip:output": "Use `-o json` for machine-readable JSON output, `-o yaml` for YAML. Default `-o pretty` outputs a human-friendly table.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		outputType, _ := cmd.Flags().GetString("output")
		if err := utils.ValidateOutputType(outputType, "pretty", "json", "yaml"); err != nil {
			return err
		}
		spinner := utils.NewSpinner("Loading...")
		mode, _ := cmd.Flags().GetString("mode")
		workspace, _ := cmd.Flags().GetString("workspace")
		includeContent, _ := cmd.Flags().GetString("include-content")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		mgmntClient := utils.GetSuprSendMgmntClient()
		translations, err := mgmntClient.ListTranslations(workspace, mode, includeContent, limit, offset)
		if err != nil {
			log.WithError(err).Error("Couldn't fetch translations")
			return clierr.Wrap(err, clierr.CodeAPIInternal, "")
		}
		spinner.Stop(fmt.Sprintf("Listed %d translation files from %s in %s mode", len(translations.Results), workspace, mode))
		if len(translations.Results) == 0 && utils.IsOutputPiped() {
			utils.OutputData([]any{}, outputType)
			return nil
		}
		utils.OutputData(translations.Results, outputType)
		utils.NoteMoreResults("translation files", len(translations.Results), offset, translations.Meta.Count)
		return nil
	},
}

func init() {
	translationListCmd.Flags().String("include-content", "false", "Include translation file content in the response (true/false)")
	translationListCmd.Flags().IntP("limit", "l", 0, utils.LimitFlagHelp("translation files"))
	translationListCmd.Flags().Int("offset", 0, "Number of translations to skip for pagination")
	translationListCmd.Flags().StringP("mode", "m", "live", "Version mode: draft or live")
	translationListCmd.Flags().StringP("output", "o", "pretty", "Output format: pretty, json, or yaml")
	TranslationCmd.PersistentFlags().StringP("workspace", "w", "", config.WorkspaceFlagHelp)
	TranslationCmd.AddCommand(translationListCmd)
}
