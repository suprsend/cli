/*
Copyright © 2025 SuprSend
*/
package template

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
)

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List templates for a workspace",
	Long:  `List the templates in a workspace: all of them unless --limit is given. Returns each template's slug, name, description, status, tags and enabled channels. Use --mode to switch between draft and live versions.`,
	Example: `  # List all templates (live mode)
  suprsend template list

  # List draft templates
  suprsend template list --mode draft

  # Paginate with JSON output
  suprsend template list --limit 50 --output json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		spinner := utils.NewSpinner("Loading...")
		workspace, _ := cmd.Flags().GetString("workspace")
		mgmntClient := utils.GetSuprSendMgmntClient()

		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		mode, _ := cmd.Flags().GetString("mode")

		templates, err := mgmntClient.ListTemplates(workspace, limit, offset, mode)
		if err != nil {
			spinner.Stop("")
			return clierr.Wrap(err, clierr.CodeAPIInternal, "couldn't list templates")
		}

		spinner.Stop(fmt.Sprintf("Listed %d templates from %s with offset %d", len(templates.Results), workspace, offset))
		outputType, _ := cmd.Flags().GetString("output")
		if err := utils.ValidateOutputType(outputType, "pretty", "json", "yaml"); err != nil {
			return err
		}

		if len(templates.Results) == 0 && utils.IsOutputPiped() {
			utils.OutputData([]interface{}{}, outputType)
			return nil
		}
		utils.OutputData(templates.Results, outputType)
		utils.NoteMoreResults("templates", len(templates.Results), offset, templates.Meta.Count)
		return nil
	},
}

func init() {
	templateListCmd.PersistentFlags().IntP("limit", "l", 0, utils.LimitFlagHelp("templates"))
	templateListCmd.PersistentFlags().Int("offset", 0, "Number of templates to skip for pagination")
	templateListCmd.PersistentFlags().StringP("mode", "m", "live", "Version mode: draft or live")
	templateListCmd.PersistentFlags().StringP("output", "o", "pretty", "Output format: pretty, json, or yaml")
	templateListCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		cmd.Parent().HelpFunc()(cmd, args)
	})
	TemplateCmd.PersistentFlags().StringP("workspace", "w", "", config.WorkspaceFlagHelp)
	TemplateCmd.AddCommand(templateListCmd)
}
