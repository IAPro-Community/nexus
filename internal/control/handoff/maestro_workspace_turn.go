package handoff

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// Call the installed public npm CLI entrypoint with the exact task supplied
// through stdin, never OS argv or a shell. The official route explain --compact
// command is the routing authority. No imports of Maestro internal modules.
const maestroRouteStdinAdapter = `
const fs = require("node:fs");
const cli = process.argv[1];
const prompt = fs.readFileSync(0, "utf8");
process.argv = [process.execPath, cli, "route", "explain", "--compact", prompt.trim()];
require(cli);
`

// Resolve the public npm CLI using the shared executable resolver. Unknown
// wrappers fail closed instead of executing a guessed shell command.
func maestroRouteEntrypoint() (string, string, error) {
	resolved, err := runtime.ResolveCommand("orquestrador-maestro")
	if err != nil {
		return "", "", maestro.ErrPreparation
	}
	entry := resolved.ArtifactPath
	node := ""
	if len(resolved.PrefixArgs) == 1 && strings.EqualFold(filepath.Ext(resolved.PrefixArgs[0]), ".js") &&
		(strings.EqualFold(filepath.Base(resolved.LauncherPath), "node.exe") || filepath.Base(resolved.LauncherPath) == "node") {
		entry = resolved.PrefixArgs[0]
		node = resolved.LauncherPath
	} else if len(resolved.PrefixArgs) != 0 {
		return "", "", maestro.ErrPreparation
	}
	entry, err = filepath.EvalSymlinks(entry)
	if err != nil || !filepath.IsAbs(entry) || filepath.Base(entry) != "orquestrador-maestro.js" {
		return "", "", maestro.ErrPreparation
	}
	file, err := os.Open(entry)
	if err != nil {
		return "", "", maestro.ErrPreparation
	}
	defer file.Close()
	header := make([]byte, 64)
	n, err := file.Read(header)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", maestro.ErrPreparation
	}
	if !bytes.HasPrefix(header[:n], []byte("#!/usr/bin/env node")) {
		return "", "", maestro.ErrPreparation
	}
	if node == "" {
		node, err = runtime.LookPath("node")
		if err != nil {
			return "", "", maestro.ErrPreparation
		}
	}
	return node, entry, nil
}

type boundedMaestroRoute struct{ buf bytes.Buffer }

func (b *boundedMaestroRoute) Write(p []byte) (int, error) {
	if len(p) > 128*1024-b.buf.Len() {
		return 0, maestro.ErrInvalidResponse
	}
	return b.buf.Write(p)
}

// decodeMaestroCompactRoute projects only facts returned by the official
// router. Correlation metadata belongs to the Nexus caller, not Maestro.
// Pointer fields distinguish omitted/false/zero values in the CLI response.
func decodeMaestroCompactRoute(raw []byte, request maestro.TurnRequest) (maestro.PreparedTurn, error) {
	var route struct {
		RoutingVersion             *int  `json:"routingVersion"`
		Complexity                 string `json:"complexity"`
		ContextBudget              *int  `json:"contextBudget"`
		EstimatedSkillTokens       *int  `json:"estimatedSkillTokens"`
		EstimatedContextOverBudget *bool `json:"estimatedContextOverBudget"`
		AllowSubagents             *bool `json:"allowSubagents"`
		Skills                     *[]struct {
			ID string `json:"id"`
		} `json:"skills"`
	}
	if len(raw) == 0 || len(raw) > 128*1024 || json.Unmarshal(raw, &route) != nil ||
		route.RoutingVersion == nil || route.ContextBudget == nil || route.EstimatedSkillTokens == nil ||
		route.EstimatedContextOverBudget == nil || route.AllowSubagents == nil || route.Skills == nil ||
		len(*route.Skills) > 128 {
		return maestro.PreparedTurn{}, maestro.ErrInvalidResponse
	}
	digest := sha256.Sum256([]byte(request.Prompt))
	p := maestro.PreparedTurn{
		SchemaVersion: maestro.SchemaVersion, TurnID: request.TurnID, SessionID: request.SessionID,
		Provider: request.Provider, PromptDigest: hex.EncodeToString(digest[:]),
		RoutingVersion: *route.RoutingVersion, Complexity: route.Complexity, ContextBudget: *route.ContextBudget,
		EstimatedSkillTokens: *route.EstimatedSkillTokens, EstimatedContextOverBudget: *route.EstimatedContextOverBudget,
		SubagentsEligible: *route.AllowSubagents, Skills: make([]string, 0, len(*route.Skills)),
		ContinuationOwner: "native-provider", DispatchAllowed: false,
	}
	seen := make(map[string]bool)
	for _, skill := range *route.Skills {
		if !seen[skill.ID] {
			p.Skills = append(p.Skills, skill.ID)
			seen[skill.ID] = true
		}
	}
	if err := p.ValidateFor(request); err != nil {
		return maestro.PreparedTurn{}, err
	}
	return p, nil
}

// FetchMaestroWorkspaceTurn uses the existing public route explain command.
// The task is never an OS argument. Leading CLI options are rejected because
// the public route parser has no positional -- delimiter. No fallback.
func FetchMaestroWorkspaceTurn(ctx context.Context, request maestro.TurnRequest) (maestro.PreparedTurn, error) {
	request.Provider = maestro.CanonicalProvider(request.Provider)
	if err := request.Validate(); err != nil {
		return maestro.PreparedTurn{}, err
	}
	if strings.HasPrefix(strings.TrimSpace(request.Prompt), "--") {
		return maestro.PreparedTurn{}, maestro.ErrInvalidRequest
	}
	node, entry, err := maestroRouteEntrypoint()
	if err != nil {
		return maestro.PreparedTurn{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := executil.CommandContext(ctx, node, "-e", maestroRouteStdinAdapter, entry)
	cmd.Dir = request.CWD
	cmd.Stdin = strings.NewReader(request.Prompt)
	var output boundedMaestroRoute
	cmd.Stdout = &output
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return maestro.PreparedTurn{}, ctx.Err()
		}
		return maestro.PreparedTurn{}, maestro.ErrPreparation
	}
	return decodeMaestroCompactRoute(output.buf.Bytes(), request)
}
