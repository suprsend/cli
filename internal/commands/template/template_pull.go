/*
Copyright © 2025 SuprSend
*/
package template

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
	"golang.org/x/sync/errgroup"
)

// templateFetchConcurrency caps in-flight template detail fetches when pulling
// the full workspace. Each template requires three sequential GETs (variants,
// mock data, variant order); fanning out across templates is the easy win.
const templateFetchConcurrency = 20

type TemplateResult struct {
	Slug            string                      `json:"slug"`
	Name            string                      `json:"name"`
	Description     string                      `json:"description"`
	Tags            []string                    `json:"tags"`
	EnabledChannels []string                    `json:"enabled_channels"`
	Variants        []map[string]any            `json:"variants"`
	MockData        map[string]any              `json:"mock_data,omitempty"`
	VariantOrder    *mgmnt.VariantOrderResponse `json:"variant_order,omitempty"`
	// Draft is the workspace's draft of the template, fetched for the state
	// file (FetchOptions.WithDraft) when another mode was pulled. Nil when
	// it wasn't asked for or couldn't be fetched.
	Draft *TemplateResult `json:"-"`
}

// FetchOptions configures optional callbacks for FetchTemplates. Both fields
// are safe to leave nil — sync.go does — in which case FetchTemplates buffers
// every template into the returned slice with no incremental signal.
//
// OnListed fires exactly once after the workspace listing completes,
// before any per-template fetch starts. The argument is the total template
// count and lets streaming consumers prepare progress UI.
//
// OnResult fires once per successfully-fetched template, from the
// concurrent fetch goroutines. Implementations must be goroutine-safe —
// guard any shared state (file writes are typically safe per-template,
// shared counters need an atomic).
type FetchOptions struct {
	OnListed func(total int)
	OnResult func(TemplateResult)
	// OnFetchError is called for each template skipped because its variants
	// couldn't be fetched. Like OnResult, it runs concurrently.
	OnFetchError func(slug string, err error)
	// WithDraft also fetches each template's draft when mode isn't draft
	// (four more GETs per template), for RecordPulled: push
	// compares with the draft, whatever mode was pulled.
	WithDraft bool
}

// attachDraft sets r.Draft when opts ask for it.
func attachDraft(client *mgmnt.SS_MgmntClient, workspace, mode string, r *TemplateResult, opts FetchOptions) {
	if !opts.WithDraft || mode == "draft" {
		return
	}
	draft, exists, err := fetchDraft(client, workspace, r.Slug)
	if err != nil || !exists {
		log.Debugf("templates/%s: couldn't fetch the draft to record: %v", r.Slug, err)
		return
	}
	r.Draft = &draft
}

// FetchTemplates fetches either one template (when slug != "") or all templates
// from the workspace, returning the assembled results ready to hand to
// WriteTemplatesToFiles. Per-template fetch errors when slug == "" are logged
// and the offending template is skipped; only failures while listing templates
// or fetching a specifically requested slug are returned.
//
// opts is optional; pass FetchOptions{} when no streaming signal is needed.
func FetchTemplates(client *mgmnt.SS_MgmntClient, workspace, mode, slug string, opts FetchOptions) ([]TemplateResult, error) {
	var results []TemplateResult

	if slug != "" {
		tmpl, err := client.GetTemplate(workspace, slug, mode)
		if err != nil {
			return nil, clierr.Wrap(err, clierr.CodeAPIInternal, fmt.Sprintf("couldn't fetch template %s", slug))
		}
		variants, err := client.GetTemplateVariants(workspace, slug, mode)
		if err != nil {
			return nil, clierr.Wrap(err, clierr.CodeAPIInternal, fmt.Sprintf("couldn't fetch variants for template %s", slug))
		}
		mockData, err := client.GetTemplateMockData(workspace, slug, mode)
		if err != nil {
			log.WithError(err).Warnf("Couldn't fetch mock data for template: %s", slug)
		}
		variantOrder, err := client.GetVariantOrder(workspace, slug, mode)
		if err != nil {
			log.WithError(err).Warnf("Couldn't fetch variant order for template: %s", slug)
		}
		r := TemplateResult{
			Slug:            slug,
			Name:            tmpl.Name,
			Description:     tmpl.Description,
			Tags:            tmpl.Tags,
			EnabledChannels: tmpl.EnabledChannels,
			Variants:        variants,
			MockData:        mockData,
			VariantOrder:    variantOrder,
		}
		attachDraft(client, workspace, mode, &r, opts)
		if opts.OnListed != nil {
			opts.OnListed(1)
		}
		if opts.OnResult != nil {
			opts.OnResult(r)
		}
		results = append(results, r)
		return results, nil
	}

	templates, err := client.ListTemplates(workspace, 0, 0, mode)
	if err != nil {
		return nil, clierr.Wrap(err, clierr.CodeAPIInternal, "couldn't fetch templates")
	}
	// The list can contain a phantom entry with an empty slug; no endpoint can
	// fetch (or push) it, so skip it instead of failing every pull.
	listed := templates.Results[:0]
	for _, t := range templates.Results {
		if t.Slug == "" {
			log.Warnf("Skipping a template with an empty slug (name %q)", t.Name)
			continue
		}
		listed = append(listed, t)
	}
	templates.Results = listed
	if opts.OnListed != nil {
		opts.OnListed(len(templates.Results))
	}

	// Per-template fetch is three sequential GETs; for workspaces with many
	// templates the serial form takes minutes. Parallelize across templates
	// with bounded concurrency. A failed variants fetch skips that template
	// (slot stays nil); mock-data / variant-order failures only log.
	slots := make([]*TemplateResult, len(templates.Results))
	g := new(errgroup.Group)
	g.SetLimit(templateFetchConcurrency)
	for i, t := range templates.Results {
		i, t := i, t
		g.Go(func() error {
			variants, err := client.GetTemplateVariants(workspace, t.Slug, mode)
			if err != nil {
				log.WithError(err).Errorf("Couldn't fetch variants for template: %s", t.Slug)
				if opts.OnFetchError != nil {
					opts.OnFetchError(t.Slug, err)
				}
				return nil
			}
			mockData, err := client.GetTemplateMockData(workspace, t.Slug, mode)
			if err != nil {
				log.WithError(err).Warnf("Couldn't fetch mock data for template: %s", t.Slug)
			}
			variantOrder, err := client.GetVariantOrder(workspace, t.Slug, mode)
			if err != nil {
				log.WithError(err).Warnf("Couldn't fetch variant order for template: %s", t.Slug)
			}
			r := TemplateResult{
				Slug:            t.Slug,
				Name:            t.Name,
				Description:     t.Description,
				Tags:            t.Tags,
				EnabledChannels: t.EnabledChannels,
				Variants:        variants,
				MockData:        mockData,
				VariantOrder:    variantOrder,
			}
			attachDraft(client, workspace, mode, &r, opts)
			slots[i] = &r
			if opts.OnResult != nil {
				opts.OnResult(r)
			}
			return nil
		})
	}
	_ = g.Wait()

	for _, s := range slots {
		if s != nil {
			results = append(results, *s)
		}
	}
	return results, nil
}

var templatePullCmd = &cobra.Command{
	Use:   "pull [<slug>]",
	Short: "Download templates and their variants from a workspace to local files",
	Long:  "Download templates, with their variants, mock data and variant order, from a workspace to local files. Pass a slug as a positional argument or via --slug to pull a single template, or omit to pull all. Each pulled template's `<dir>/<slug>/` directory is deleted and rewritten.\n\n" + templateLayoutHelp,
	Example: `  # Pull all templates (always pass --dir in scripts and agent shells)
  suprsend template pull --dir ./suprsend/templates

  # Pull a single template by slug
  suprsend template pull welcome-email --dir ./suprsend/templates

  # Pull the draft version, using the flag form for the slug
  suprsend template pull --slug welcome-email --dir ./my-templates --mode draft`,
	Annotations: map[string]string{
		"skills:tip.a-overwrite": "Pull **deletes and recreates** the whole `<dir>/<slug>/` directory of every pulled template without asking, so local edits and local-only files inside it (e.g. a new variant) are lost. Commit or stash them first. `--force` does not affect this: it only skips the output-directory prompt shown when `--dir` is omitted and `./suprsend/templates` doesn't exist. In non-interactive shells pass `--dir` or `--force`; otherwise the command exits 64 (invalid usage) without pulling anything. If a template's mock data or variant order can't be fetched, the template is still reported `pulled`, with a warning in the result, and its directory is written without `mock_data.json` or `variant_order`.",
		"skills:tip.b-mode":      "Defaults to the **live** mode. Use `--mode draft` to mirror the pending state instead.",
		"skills:tip.c-state":     "Pull also records what it pulled in `<dir>/.suprsend-state.json`, per API host and workspace, so the next push can tell what changed locally and what changed in the workspace since. Commit that file with the templates. The record is of the workspace's **draft**, which push compares with (a live pull fetches it too, four more requests per template), so a draft that differs from the live version you pulled isn't mistaken for a later change.",
	},
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		mode, _ := cmd.Flags().GetString("mode")
		slug := utils.ResolveSlug(cmd, args)
		outputDir, _ := cmd.Flags().GetString("dir")
		force, _ := cmd.Flags().GetBool("force")

		// Directory resolution
		if outputDir == "" {
			outputDir = filepath.Join(".", "suprsend", "templates")
			if _, err := os.Stat(outputDir); os.IsNotExist(err) {
				if force {
					log.Infof("Using default directory: %s", outputDir)
				} else {
					od, success := promptForOutputDirectory()
					if !success {
						return clierr.New("output directory is required; pass --dir, or --force to use the default", clierr.CodeInvalidUsage)
					}
					outputDir = od
				}
			}
			if outputDir == "" {
				return clierr.New("no output directory specified; use --dir to set one", clierr.CodeInvalidUsage)
			}
		}

		if err := ensureOutputDirectory(outputDir); err != nil {
			return err
		}
		if err := EnsureTemplatesOutputDir(outputDir); err != nil {
			return err
		}

		st, err := utils.LoadState(outputDir)
		if err != nil {
			return err
		}
		report := utils.NewReport("template pull", workspace, false)
		spinner := utils.NewSpinner("Listing templates...")

		mgmntClient := utils.GetSuprSendMgmntClient()

		// Stream each template to disk as it finishes fetching, with a live
		// progress counter on the spinner. statsMu guards stats since the
		// fetch goroutines all share it.
		stats := &TemplateWriteStats{Errors: []string{}}
		var statsMu sync.Mutex
		var done atomic.Int32
		var total atomic.Int32

		_, fetchErr := FetchTemplates(mgmntClient, workspace, mode, slug, FetchOptions{
			WithDraft: true,
			OnListed: func(n int) {
				total.Store(int32(n))
				stats.Total = n
				spinner.UpdateMessage(fmt.Sprintf("Pulled 0/%d templates", n))
			},
			OnResult: func(t TemplateResult) {
				statsMu.Lock()
				failedBefore := stats.Failed
				if err := WriteOneTemplate(t, outputDir, stats); err != nil || stats.Failed > failedBefore {
					report.Fail("templates/"+t.Slug, err)
				} else {
					RecordPulled(st, workspace, outputDir, t)
					report.Add("templates/"+t.Slug, utils.StatusPulled, fmt.Sprintf("%d variant(s)", len(t.Variants)))
				}
				statsMu.Unlock()
				n := done.Add(1)
				spinner.UpdateMessage(fmt.Sprintf("Pulled %d/%d templates", n, total.Load()))
			},
			OnFetchError: func(slug string, err error) {
				statsMu.Lock()
				stats.Failed++
				stats.Errors = append(stats.Errors, clierr.ItemFailure("templates/"+slug, "couldn't fetch variants", err))
				report.Fail("templates/"+slug, err)
				statsMu.Unlock()
			},
		})
		spinner.Stop("")
		saveState(st)
		if fetchErr != nil {
			return report.Finish(fetchErr)
		}
		if stats.Failed > 0 {
			return report.Finish(clierr.Failures(fmt.Sprintf("%d template(s) failed to pull", stats.Failed), stats.Errors, clierr.CodeAPIInternal))
		}
		return report.Finish(nil)
	},
}

func init() {
	templatePullCmd.PersistentFlags().StringP("mode", "m", "live", "Version mode: draft or live")
	templatePullCmd.PersistentFlags().StringP("slug", "g", "", "Slug of a specific template to pull")
	templatePullCmd.PersistentFlags().StringP("dir", "d", "", "Output directory for templates (default: ./suprsend/templates)")
	templatePullCmd.PersistentFlags().BoolP("force", "F", false, "Force using default directory without prompting")
	TemplateCmd.AddCommand(templatePullCmd)
}
