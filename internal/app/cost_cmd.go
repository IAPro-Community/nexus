package app

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	costSummaryUsage   = "Usage: nexus cost summary [--days N] [--project-id <id>] [--json]"
	costAnalyticsUsage = "Usage: nexus cost analytics [--days N] [--project-id <id>] [--json]"
)

// costCmd is the entry point of `nexus cost`. It is wiring only: every
// formula comes from the CostApplicationService / canonical store aggregates,
// never duplicated here. All subcommands are read-only over the local cost
// observation ledger.
func costCmd(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(costSummaryUsage)
		fmt.Println(localization.T("cost.help.summary"))
		fmt.Println(costAnalyticsUsage)
		fmt.Println(localization.T("cost.help.analytics"))
		return nil
	}
	switch args[0] {
	case "summary":
		return costSummaryCmd(args[1:])
	case "analytics":
		return costAnalyticsCmd(args[1:])
	default:
		return fmt.Errorf("%s", localization.T("cost.unknownSubcommand", map[string]any{
			"Verb": args[0], "Usage": costSummaryUsage,
		}))
	}
}

// costWindowFlags holds the shared read-only flags of `nexus cost` subcommands.
type costWindowFlags struct {
	days      int
	projectID string
	isJSON    bool
}

// parseCostWindowFlags parses the flag set shared by `cost summary` and
// `cost analytics`. Days validation mirrors GET /api/v1/cost/analytics:
// 1..365, default 7, same error message, never silently clamped.
func parseCostWindowFlags(args []string, usage string) (costWindowFlags, error) {
	const (
		defaultDays   = 7
		minWindowDays = 1
		maxWindowDays = 365
	)
	flags := costWindowFlags{days: defaultDays}
	parseDays := func(raw string) error {
		value, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || value < minWindowDays || value > maxWindowDays {
			// Same message and boundaries as GET /api/v1/cost/analytics.
			return fmt.Errorf("days must be between 1 and 365")
		}
		flags.days = value
		return nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			flags.isJSON = true
		case arg == "--days":
			i++
			if i >= len(args) {
				return flags, fmt.Errorf("--days requires a value; %s", usage)
			}
			if err := parseDays(args[i]); err != nil {
				return flags, err
			}
		case strings.HasPrefix(arg, "--days="):
			if err := parseDays(strings.TrimPrefix(arg, "--days=")); err != nil {
				return flags, err
			}
		case arg == "--project-id":
			i++
			if i >= len(args) {
				return flags, fmt.Errorf("--project-id requires a value; %s", usage)
			}
			flags.projectID = strings.TrimSpace(args[i])
		case strings.HasPrefix(arg, "--project-id="):
			flags.projectID = strings.TrimSpace(strings.TrimPrefix(arg, "--project-id="))
		default:
			return flags, fmt.Errorf("unknown flag %q; %s", arg, usage)
		}
	}
	return flags, nil
}

// fetchCostAnalytics is the single call into CostApplicationService.Analytics —
// the exact same source as GET /api/v1/cost/analytics. No aggregation formula,
// truncation rule or cost-evidence classification is duplicated in the CLI.
func fetchCostAnalytics(projectID string, days int) (nexus.CostAnalyticsReport, error) {
	svc := nexus.NewCostApplicationService(nexus.Default().Store())
	return svc.Analytics(context.Background(), projectID, days)
}

// printCostAnalyticsJSON emits the CostAnalyticsReport integral, with the same
// schema as GET /api/v1/cost/analytics, so CLI, web and TUI share one fixture.
func printCostAnalyticsJSON(report nexus.CostAnalyticsReport) error {
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// costSummaryCmd renders `nexus cost summary`. With --json it emits exactly
// the same schema as GET /api/v1/cost/analytics (CostAnalyticsReport), so
// CLI, web and TUI surfaces share one fixture. Days validation mirrors the
// HTTP handler: 1..365, default 7.
func costSummaryCmd(args []string) error {
	flags, err := parseCostWindowFlags(args, costSummaryUsage)
	if err != nil {
		return err
	}
	report, err := fetchCostAnalytics(flags.projectID, flags.days)
	if err != nil {
		return err
	}
	if flags.isJSON {
		return printCostAnalyticsJSON(report)
	}

	total := report.Total
	fmt.Println(localization.T("cost.summary.title", map[string]any{"Days": report.Days}))
	if report.ProjectID != "" {
		costField(localization.T("cost.field.project"), report.ProjectID)
	}
	costField(localization.T("cost.field.source"), report.Source)
	costField(localization.T("cost.field.since"), report.Since.Format("2006-01-02 15:04 UTC"))
	costField(localization.T("cost.summary.observations"), localization.T("cost.value.observationsSummary", map[string]any{
		"Count": total.ObservationCount, "Failed": total.InvocationsFailed,
	}))
	if total.ErrorRate != nil {
		costField(localization.T("cost.field.errorRate"), localization.T("cost.value.percent", map[string]any{
			"Value": fmt.Sprintf("%.1f", *total.ErrorRate*100),
		}))
	}
	if total.AvgDurationMS != nil {
		costField(localization.T("cost.field.avgDuration"), localization.T("cost.value.millis", map[string]any{
			"Value": fmt.Sprintf("%.0f", *total.AvgDurationMS),
		}))
	}
	if total.AvgTTFTMS != nil {
		costField(localization.T("cost.field.avgTTFT"), localization.T("cost.value.millis", map[string]any{
			"Value": fmt.Sprintf("%.0f", *total.AvgTTFTMS),
		}))
	}
	if total.AvgOutputTokensPerSecond != nil {
		costField(localization.T("cost.field.throughput"), localization.T("cost.value.tokensPerSecond", map[string]any{
			"Value": fmt.Sprintf("%.1f", *total.AvgOutputTokensPerSecond),
		}))
	}
	fmt.Println(localization.T("cost.summary.providerCost", map[string]any{"Micro": total.ProviderReportedMicroUSD}))
	fmt.Println(localization.T("cost.summary.costClasses", map[string]any{
		"API": total.APIEquivalentMicroUSD, "Inferred": total.InferredMicroUSD,
		"Unclassified": total.UnclassifiedMicroUSD,
	}))
	if len(report.ByModel) > 0 {
		fmt.Println(localization.T("cost.summary.topModels"))
		limit := len(report.ByModel)
		if limit > 5 {
			limit = 5
		}
		for _, row := range report.ByModel[:limit] {
			model := strings.TrimSpace(row.Provider + "/" + row.Model)
			fmt.Println(localization.T("cost.summary.modelRow", map[string]any{
				"Model": fmt.Sprintf("%-40s", model), "Count": row.ObservationCount,
				"Failure": costModelFailureSuffix(row),
			}))
		}
	}
	return nil
}

// costAnalyticsCmd renders `nexus cost analytics`. With --json it prints the
// CostAnalyticsReport integral — identical schema to GET /api/v1/cost/analytics
// for the same ledger (source, total with invocation/error observability,
// by_day, by_model, models_truncated). The human path is a summarized view:
// period, observations, cost evidence classes kept separate (provider-reported
// vs API-equivalent vs unknown) and the top 5 models ranked by recorded cost.
func costAnalyticsCmd(args []string) error {
	flags, err := parseCostWindowFlags(args, costAnalyticsUsage)
	if err != nil {
		return err
	}
	report, err := fetchCostAnalytics(flags.projectID, flags.days)
	if err != nil {
		return err
	}
	if flags.isJSON {
		return printCostAnalyticsJSON(report)
	}
	return renderCostAnalyticsHuman(report)
}

// renderCostAnalyticsHuman renders the summarized human view of the analytics
// report. Cost evidence classes stay separate — they are never merged into a
// fictional bill. Unmeasured averages are omitted instead of printed as
// synthetic zeros, and unknown-cost evidence keeps its observation count
// (UNKNOWN != 0): missing classification is never coerced into a fabricated 0.
func renderCostAnalyticsHuman(report nexus.CostAnalyticsReport) error {
	total := report.Total
	fmt.Println(localization.T("cost.analytics.title", map[string]any{"Days": report.Days}))
	if report.ProjectID != "" {
		costField(localization.T("cost.field.project"), report.ProjectID)
	}
	costField(localization.T("cost.field.source"), report.Source)
	costField(localization.T("cost.field.since"), report.Since.Format("2006-01-02 15:04 UTC"))
	costField(localization.T("cost.summary.observations"), localization.T("cost.value.observationsAnalytics", map[string]any{
		"Count": total.ObservationCount, "Total": total.InvocationsTotal, "Failed": total.InvocationsFailed,
	}))
	if total.ErrorRate != nil {
		costField(localization.T("cost.field.errorRate"), localization.T("cost.value.percent", map[string]any{
			"Value": fmt.Sprintf("%.1f", *total.ErrorRate*100),
		}))
	}
	fmt.Println(localization.T("cost.summary.providerCost", map[string]any{"Micro": total.ProviderReportedMicroUSD}))
	fmt.Println(localization.T("cost.summary.costClasses", map[string]any{
		"API": total.APIEquivalentMicroUSD, "Inferred": total.InferredMicroUSD,
		"Unclassified": total.UnclassifiedMicroUSD,
	}))
	fmt.Println(localization.T("cost.analytics.unknownCost", map[string]any{
		"Unknown": total.UnknownCostObservations, "Count": total.ObservationCount,
	}))
	if len(report.ByModel) > 0 {
		top := costAnalyticsTopModelsByCost(report.ByModel, 5)
		fmt.Println(localization.T("cost.analytics.topModels"))
		for _, row := range top {
			fmt.Println(localization.T("cost.analytics.modelRow", map[string]any{
				"Model": fmt.Sprintf("%-40s", strings.TrimSpace(row.Provider+"/"+row.Model)),
				"Cost":  costAnalyticsModelCostLabel(row), "Count": row.ObservationCount,
				"Failure": costModelFailureSuffix(row),
			}))
		}
	}
	if report.ModelsTruncated {
		fmt.Println(localization.T("cost.analytics.truncated"))
	}
	return nil
}

// costField keeps the label column aligned across languages: translated labels
// differ in length, so the padding is computed from the rendered label instead
// of being baked into the format string.
func costField(label, value string) {
	fmt.Printf("%-18s %s\n", label+":", value)
}

// costModelFailureSuffix returns the optional ", failures: N (P%)" suffix of a
// model row; the row layout itself lives in the catalog.
func costModelFailureSuffix(row store.ModelCostAnalytics) string {
	if row.ErrorRate == nil {
		return ""
	}
	return localization.T("cost.value.failureSuffix", map[string]any{
		"Count": row.InvocationsFailed,
		"Value": fmt.Sprintf("%.1f", *row.ErrorRate*100),
	})
}

// costAnalyticsTopModelsByCost returns up to limit model rows ordered by the
// recorded cost evidence. The ordering is display-only: the classes are still
// rendered separately per row, so no merged balance is ever presented as a
// payable amount. Ties fall back to observation count and stable name order.
func costAnalyticsTopModelsByCost(rows []store.ModelCostAnalytics, limit int) []store.ModelCostAnalytics {
	ordered := make([]store.ModelCostAnalytics, len(rows))
	copy(ordered, rows)
	costEvidence := func(row store.ModelCostAnalytics) int64 {
		return row.ProviderReportedMicroUSD + row.APIEquivalentMicroUSD +
			row.InferredMicroUSD + row.UnclassifiedMicroUSD
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		ci, cj := costEvidence(ordered[i]), costEvidence(ordered[j])
		if ci != cj {
			return ci > cj
		}
		if ordered[i].ObservationCount != ordered[j].ObservationCount {
			return ordered[i].ObservationCount > ordered[j].ObservationCount
		}
		return ordered[i].Provider+ordered[i].Model < ordered[j].Provider+ordered[j].Model
	})
	if len(ordered) > limit {
		ordered = ordered[:limit]
	}
	return ordered
}

// costAnalyticsModelCostLabel describes a model row's cost evidence honestly:
// only classes that actually recorded value are listed; a row without any
// cost evidence reads "custo não medido" instead of a fabricated zero.
func costAnalyticsModelCostLabel(row store.ModelCostAnalytics) string {
	parts := make([]string, 0, 4)
	for _, class := range []struct {
		key   string
		micro int64
	}{
		{"cost.label.reported", row.ProviderReportedMicroUSD},
		{"cost.label.apiEquivalent", row.APIEquivalentMicroUSD},
		{"cost.label.inferred", row.InferredMicroUSD},
		{"cost.label.unclassified", row.UnclassifiedMicroUSD},
	} {
		if class.micro > 0 {
			parts = append(parts, localization.T(class.key, map[string]any{"Micro": class.micro}))
		}
	}
	if len(parts) == 0 {
		return localization.T("cost.label.notMeasured")
	}
	return localization.T("cost.label.prefix", map[string]any{"Parts": strings.Join(parts, ", ")})
}
