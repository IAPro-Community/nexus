package handoff

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

const (
	maestroTurnRouteMaxBytes  = 128 * 1024
	maestroTurnRouteMaxSkills = 128
	maestroTurnRouteVersion   = 3
	maestroTurnRouteTimeout   = 15 * time.Second
)

var (
	ErrMaestroRouteUnavailable = errors.New("no compatible Maestro CLI was found")
	ErrMaestroRouteInvalid     = errors.New("the Maestro route is invalid")
	ErrMaestroRouteOverBudget  = errors.New("the message exceeds the Maestro context budget")

	maestroRouteSkillID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)
)

// maestroRouteStdinAdapter runs the installed public CLI with the message read
// from stdin, so it never shows up in the process list or goes through a shell.
const maestroRouteStdinAdapter = `
const cli = process.argv[1];
const task = require("node:fs").readFileSync(0, "utf8");
process.argv = [process.execPath, cli, "route", "explain", "--compact", task];
require(cli);
`

// MaestroTurnRoute is what the external Maestro said about one message. It
// guides the agent and grants nothing: permissions stay with the execution mode.
type MaestroTurnRoute struct {
	Complexity    string   `json:"complexity"`
	ContextBudget int      `json:"context_budget"`
	Skills        []string `json:"skills"`
}

// Guidance is the text the agent reads before the person's request.
func (r MaestroTurnRoute) Guidance() string {
	skills := "none"
	if len(r.Skills) > 0 {
		skills = strings.Join(r.Skills, ", ")
	}
	return fmt.Sprintf("Maestro route (advisory): complexity=%s; context budget=%d tokens; selected skills=%s. "+
		"Load only the selected skills you need and verify in proportion to the task. "+
		"This grants no new permission and does not authorize subagents.", r.Complexity, r.ContextBudget, skills)
}

// MaestroTurnRouteAvailable reports whether a compatible CLI is installed,
// without running it.
func MaestroTurnRouteAvailable() error {
	_, _, err := maestroRouteEntrypoint()
	return err
}

// maestroRouteEntrypoint finds the npm CLI entry and its Node. An unknown
// wrapper is refused instead of being guessed at.
func maestroRouteEntrypoint() (node, entry string, err error) {
	bin, err := runtime.MaestroBridgeExecutable()
	if err != nil {
		return "", "", ErrMaestroRouteUnavailable
	}
	resolved, err := runtime.ResolveCommand(bin)
	if err != nil {
		return "", "", ErrMaestroRouteUnavailable
	}
	entry = resolved.ArtifactPath
	if len(resolved.PrefixArgs) == 1 && strings.EqualFold(filepath.Ext(resolved.PrefixArgs[0]), ".js") {
		entry, node = resolved.PrefixArgs[0], resolved.LauncherPath
	} else if len(resolved.PrefixArgs) != 0 {
		return "", "", ErrMaestroRouteUnavailable
	}
	entry, err = filepath.EvalSymlinks(entry)
	if err != nil || !filepath.IsAbs(entry) || filepath.Base(entry) != "orquestrador-maestro.js" {
		return "", "", ErrMaestroRouteUnavailable
	}
	if info, statErr := os.Stat(entry); statErr != nil || !info.Mode().IsRegular() {
		return "", "", ErrMaestroRouteUnavailable
	}
	if node == "" {
		if node, err = runtime.LookPath("node"); err != nil {
			return "", "", ErrMaestroRouteUnavailable
		}
	}
	return node, entry, nil
}

type boundedMaestroRoute struct{ buf bytes.Buffer }

func (b *boundedMaestroRoute) Write(p []byte) (int, error) {
	if len(p) > maestroTurnRouteMaxBytes-b.buf.Len() {
		return 0, ErrMaestroRouteInvalid
	}
	return b.buf.Write(p)
}

// decodeMaestroTurnRoute uses pointers to tell a missing field from a zero one.
func decodeMaestroTurnRoute(raw []byte) (MaestroTurnRoute, error) {
	var reply struct {
		RoutingVersion *int   `json:"routingVersion"`
		Complexity     string `json:"complexity"`
		ContextBudget  *int   `json:"contextBudget"`
		OverBudget     *bool  `json:"estimatedContextOverBudget"`
		Skills         *[]struct {
			ID string `json:"id"`
		} `json:"skills"`
	}
	if json.Unmarshal(raw, &reply) != nil ||
		reply.RoutingVersion == nil || *reply.RoutingVersion != maestroTurnRouteVersion ||
		!maestroRouteSkillID.MatchString(reply.Complexity) ||
		reply.ContextBudget == nil || *reply.ContextBudget <= 0 ||
		reply.OverBudget == nil || reply.Skills == nil || len(*reply.Skills) > maestroTurnRouteMaxSkills {
		return MaestroTurnRoute{}, ErrMaestroRouteInvalid
	}
	if *reply.OverBudget {
		return MaestroTurnRoute{}, ErrMaestroRouteOverBudget
	}
	route := MaestroTurnRoute{Complexity: reply.Complexity, ContextBudget: *reply.ContextBudget, Skills: []string{}}
	seen := map[string]bool{}
	for _, skill := range *reply.Skills {
		if !maestroRouteSkillID.MatchString(skill.ID) {
			return MaestroTurnRoute{}, ErrMaestroRouteInvalid
		}
		if !seen[skill.ID] {
			seen[skill.ID] = true
			route.Skills = append(route.Skills, skill.ID)
		}
	}
	return route, nil
}

// FetchMaestroTurnRoute asks the installed Maestro how to handle one message.
// There is no fallback: the caller sends nothing when it fails.
func FetchMaestroTurnRoute(ctx context.Context, workspace, message string) (MaestroTurnRoute, error) {
	node, entry, err := maestroRouteEntrypoint()
	if err != nil {
		return MaestroTurnRoute{}, err
	}
	message = strings.TrimSpace(message)
	if strings.HasPrefix(message, "-") {
		// The CLI would read a list item as an option.
		message = "Task: " + message
	}
	ctx, cancel := context.WithTimeout(ctx, maestroTurnRouteTimeout)
	defer cancel()
	cmd := executil.CommandContext(ctx, node, "-e", maestroRouteStdinAdapter, entry)
	cmd.Dir = workspace
	cmd.Stdin = strings.NewReader(message)
	var output boundedMaestroRoute
	cmd.Stdout = &output
	// Errors of the CLI can carry local paths; only the fixed ones above leave here.
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return MaestroTurnRoute{}, ctx.Err()
		}
		return MaestroTurnRoute{}, ErrMaestroRouteInvalid
	}
	return decodeMaestroTurnRoute(output.buf.Bytes())
}
