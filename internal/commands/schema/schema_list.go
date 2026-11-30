package schema

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
)

var schemaListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the trigger payload schemas in a workspace",
	Long:  `List the trigger payload schemas in a workspace: all of them unless --limit is given. Returns each schema's slug, name, description and is_enabled. Use --mode to switch between draft and live versions.`,
	Example: `  # List all schemas (live mode)
  suprsend schema list

  # List draft schemas
  suprsend schema list --mode draft

  # Paginate with JSON output
  suprsend schema list --limit 50 --output json`,
	Annotations: map[string]string{
		"skills:tip:output": "Use `-o json` for machine-readable JSON output, `-o yaml` for YAML. Default `-o pretty` outputs a human-friendly table.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		mode, _ := cmd.Flags().GetString("mode")

		spinner := utils.NewSpinner("Loading...")

		mgmntClient := utils.GetSuprSendMgmntClient()
		schemas, err := mgmntClient.ListSchema(workspace, limit, offset, mode)
		if err != nil {
			log.WithError(err).Error("Couldn't fetch schemas")
			return clierr.Wrap(err, clierr.CodeAPIInternal, "")
		}
		spinner.Stop(fmt.Sprintf("Listed %d schemas from %s with offset %d", len(schemas.Results), workspace, offset))

		outputType, _ := cmd.Flags().GetString("output")
		if err := utils.ValidateOutputType(outputType, "pretty", "json", "yaml"); err != nil {
			return err
		}
		if len(schemas.Results) == 0 && utils.IsOutputPiped() {
			utils.OutputData([]interface{}{}, outputType)
			return nil
		}
		filteredSchemas := filterSchemaData(schemas.Results)
		utils.OutputData(filteredSchemas, outputType)
		utils.NoteMoreResults("schemas", len(schemas.Results), offset, schemas.Meta.Count)
		return nil
	},
}

func init() {
	schemaListCmd.PersistentFlags().IntP("limit", "l", 0, utils.LimitFlagHelp("schemas"))
	schemaListCmd.PersistentFlags().Int("offset", 0, "Number of schemas to skip for pagination")
	schemaListCmd.PersistentFlags().StringP("mode", "m", "live", "Version mode: draft or live")
	schemaListCmd.PersistentFlags().StringP("output", "o", "pretty", "Output format: pretty, json, or yaml")

	SchemaCmd.PersistentFlags().StringP("workspace", "w", "", config.WorkspaceFlagHelp)
	SchemaCmd.AddCommand(schemaListCmd)
}
