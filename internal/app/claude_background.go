package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/IAPro-Community/nexus/internal/conversation"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// claudeSessionVerbs are the Claude commands that act on one background session.
var claudeSessionVerbs = []string{"attach", "logs", "stop", "kill", "rm", "respawn"}

// runClaudeSessionCommand answers `nexus claude agents` and `nexus claude
// attach <id>` for every account. handled is false for any other command line.
func runClaudeSessionCommand(requested string, args []string) (handled bool, err error) {
	verb, account := requested, ""
	if requested == "" || claudeProfileExists(requested) {
		if len(args) == 0 {
			return false, nil
		}
		verb, account, args = args[0], requested, args[1:]
	}
	if verb == "agents" && account == "" {
		return true, listClaudeBackground(os.Stdout, args)
	}
	if !slices.Contains(claudeSessionVerbs, verb) {
		return false, nil
	}
	if account == "" {
		if len(args) == 0 || strings.HasPrefix(args[0], "-") {
			return true, errors.New(localization.T("background.needID", map[string]any{"Command": progName() + " claude " + verb}))
		}
		session, err := findClaudeBackground(claude.BackgroundSessions(), args[0])
		if err != nil {
			return true, err
		}
		account, args = session.Profile, append([]string{session.ID}, args[1:]...)
	}
	return true, claude.RunSessionCommand(context.Background(), account, append([]string{verb}, args...), os.Stdin, os.Stdout, os.Stderr)
}

func claudeProfileExists(name string) bool {
	root, err := config.ProfileRoot("claude", name)
	if err != nil {
		return false
	}
	_, err = os.Stat(root)
	return err == nil
}

// findClaudeBackground matches an exact id, or an id prefix or part of the
// name that only one session has.
func findClaudeBackground(sessions []claude.BackgroundSession, target string) (claude.BackgroundSession, error) {
	var found []claude.BackgroundSession
	for _, s := range sessions {
		if s.ID == target || s.SessionID == target {
			return s, nil
		}
		if strings.HasPrefix(s.ID, target) || strings.Contains(strings.ToLower(s.Name), strings.ToLower(target)) {
			found = append(found, s)
		}
	}
	if len(found) == 1 {
		return found[0], nil
	}
	key := "background.notFound"
	if len(found) > 1 {
		key = "background.ambiguous"
	}
	return claude.BackgroundSession{}, errors.New(localization.T(key, map[string]any{
		"Target": target, "Command": progName() + " claude agents --all",
	}))
}

func listClaudeBackground(out io.Writer, args []string) error {
	all, asJSON := false, false
	for _, arg := range args {
		switch arg {
		case "--all":
			all = true
		case "--json":
			asJSON = true
		default:
			return errors.New(localization.T("background.agentsUsage", map[string]any{"Program": progName()}))
		}
	}
	sessions := []claude.BackgroundSession{}
	for _, s := range claude.BackgroundSessions() {
		if all || s.Running {
			sessions = append(sessions, s)
		}
	}
	if asJSON {
		return json.NewEncoder(out).Encode(sessions)
	}
	if len(sessions) == 0 {
		_, err := fmt.Fprintln(out, localization.T("background.none"))
		return err
	}
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, localization.T("background.columns"))
	for _, s := range sessions {
		state := "background.stopped"
		if s.Running && s.Idle {
			state = "background.idle"
		} else if s.Running {
			state = "background.active"
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", s.ID, s.Profile, localization.T(state), filepath.Base(s.Workspace), s.Name)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, localization.T("background.openHint", map[string]any{"Program": progName()}))
	return err
}

// claudeLaunch is what remains to launch after looking at open sessions.
type claudeLaunch struct {
	profile string
	args    []string
	done    bool // the conversation was opened in its own account
}

// prepareClaudeLaunch resolves --continue and --resume <id> before an account
// is chosen, because a background conversation opens only in its own account.
func prepareClaudeLaunch(requested string, args []string) (claudeLaunch, error) {
	launch := claudeLaunch{profile: requested, args: args}
	fork := hasProviderLaunchFlag(args, "--fork-session")
	explicit, _ := resolveProfileSelection(requested)
	var target string
	var rest []string
	var background *claude.BackgroundSession

	continuing := hasProviderLaunchFlag(args, "--continue") || slices.Contains(args, "-c")
	if continuing {
		rest = slices.DeleteFunc(removeProviderLaunchFlag(args, "--continue"), func(arg string) bool { return arg == "-c" })
		choice, err := chooseClaudeConversation(explicit, mustWorkingDirectory(), fork)
		if err != nil {
			return launch, err
		}
		target, background = choice.id, choice.background
		if choice.skippedOpen {
			fmt.Fprintln(os.Stderr, localization.T("background.skippedOpen"))
		}
	} else if target, rest = takeResumeTarget(args); target != "" && !fork {
		for _, s := range claude.BackgroundSessions() {
			if s.Running && (s.SessionID == target || s.ID == target) {
				background = &s
				break
			}
		}
	}
	if background == nil {
		if !continuing {
			return launch, nil
		}
		launch.args = append([]string{"--resume", target}, rest...)
		return launch, nil
	}
	return openClaudeBackground(*background, requested, explicit, rest)
}

// takeResumeTarget separates `--resume <id>` from the other arguments.
func takeResumeTarget(args []string) (string, []string) {
	for i, arg := range args {
		if id, ok := strings.CutPrefix(arg, "--resume="); ok {
			return id, slices.Delete(slices.Clone(args), i, i+1)
		}
		if (arg == "--resume" || arg == "-r") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			return args[i+1], slices.Delete(slices.Clone(args), i, i+2)
		}
	}
	return "", args
}

type claudeChoice struct {
	id          string
	background  *claude.BackgroundSession
	skippedOpen bool
}

func chooseClaudeConversation(explicit, workspace string, fork bool) (claudeChoice, error) {
	var items []conversation.Conversation
	for _, item := range conversation.ListRecent(0, workspace) {
		if item.Provider == "claude" && !item.Automation && sessionWorkspaceMatches(item.Workspace, workspace) &&
			(explicit == "" || claude.HasConversation(explicit, item.ID)) {
			items = append(items, item)
		}
	}
	slices.SortStableFunc(items, func(a, b conversation.Conversation) int { return b.LastModified.Compare(a.LastModified) })
	choice := pickClaudeConversation(items, claude.BackgroundSessions(), claude.OpenConversations(), fork, func(item conversation.Conversation) bool {
		return claude.ConversationEmpty(item.Profile, item.ID)
	})
	switch {
	case choice.id != "" || choice.background != nil:
		return choice, nil
	case choice.skippedOpen:
		return choice, errors.New(localization.T("background.allOpen", map[string]any{"Program": progName()}))
	}
	return choice, fmt.Errorf("no recent claude session found for profile %s", explicit)
}

// pickClaudeConversation takes the newest conversation that can be continued.
// Items arrive newest first.
func pickClaudeConversation(items []conversation.Conversation, sessions []claude.BackgroundSession, open map[string]bool, fork bool, empty func(conversation.Conversation) bool) claudeChoice {
	background := map[string]*claude.BackgroundSession{}
	for i := range sessions {
		if s := &sessions[i]; s.Running && !fork {
			background[s.SessionID] = s
			if s.MovedFrom != "" && background[s.MovedFrom] == nil {
				background[s.MovedFrom] = s
			}
		}
	}
	var choice claudeChoice
	for _, item := range items {
		if open[item.ID] && !fork {
			choice.skippedOpen = true
			continue
		}
		if s := background[item.ID]; s != nil {
			choice.background = s
			return choice
		}
		if empty(item) {
			continue
		}
		choice.id = item.ID
		return choice
	}
	return choice
}

// openClaudeBackground reopens the conversation where it is running. It moves
// to another account only after the person agrees to stop it there.
func openClaudeBackground(s claude.BackgroundSession, requested, explicit string, rest []string) (claudeLaunch, error) {
	command := progName() + " claude attach " + s.ID
	if !IsTerminal() || hasProviderLaunchFlag(rest, "-p") || hasProviderLaunchFlag(rest, "--print") {
		return claudeLaunch{}, errors.New(localization.T("background.needsTTY", map[string]any{"Account": s.Profile, "Command": command}))
	}
	elsewhere := explicit != "" && explicit != s.Profile
	exhausted, reset := false, time.Time{}
	if !elsewhere {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		exhausted, reset = quotaExhausted(profile.RefreshUsageSnapshotContext(ctx, "claude", s.Profile), time.Now())
	}
	if elsewhere || exhausted {
		move, err := askMoveClaudeSession(os.Stdin, os.Stderr, s, explicit, exhausted, reset)
		if err != nil {
			return claudeLaunch{}, err
		}
		if move {
			return moveClaudeSession(s, requested, rest)
		}
	}
	fmt.Fprintln(os.Stderr, localization.T("background.opening", map[string]any{"Account": s.Profile}))
	if len(rest) > 0 {
		fmt.Fprintln(os.Stderr, localization.T("background.ignored", map[string]any{"Args": strings.Join(rest, " ")}))
	}
	return claudeLaunch{done: true}, claude.RunSessionCommand(context.Background(), s.Profile, []string{"attach", s.ID}, os.Stdin, os.Stdout, os.Stderr)
}

func moveClaudeSession(s claude.BackgroundSession, requested string, rest []string) (claudeLaunch, error) {
	// Checked before stopping: a session is never ended without a way back.
	if s.ResumableID() == "" {
		return claudeLaunch{}, errors.New(localization.T("background.nothingToResume", map[string]any{"Account": s.Profile}))
	}
	if err := s.Stop(context.Background()); err != nil {
		return claudeLaunch{}, fmt.Errorf("%s: %w", localization.T("background.stopFailed", map[string]any{"Account": s.Profile}), err)
	}
	// Stopping may have saved new messages, so the target is read again.
	target := s.ResumableID()
	fmt.Fprintln(os.Stderr, localization.T("background.moved", map[string]any{
		"Account": s.Profile, "Command": progName() + " claude --resume " + target,
	}))
	return claudeLaunch{profile: requested, args: append([]string{"--resume", target}, rest...)}, nil
}

// quotaExhausted needs measured evidence; an unknown quota is not exhausted.
func quotaExhausted(snapshot model.UsageSnapshot, now time.Time) (bool, time.Time) {
	exhausted, reset := false, time.Time{}
	for _, w := range snapshot.Windows {
		if w.RemainingPercent == nil || *w.RemainingPercent > 0 || (w.ResetTime != nil && !w.ResetTime.After(now)) {
			continue
		}
		exhausted = true
		if w.ResetTime != nil && w.ResetTime.After(reset) {
			reset = *w.ResetTime
		}
	}
	return exhausted, reset
}

func askMoveClaudeSession(in io.Reader, out io.Writer, s claude.BackgroundSession, explicit string, exhausted bool, reset time.Time) (move bool, err error) {
	data := map[string]any{"Account": s.Profile, "Target": explicit, "Reset": reset.Local().Format("02/01 15:04")}
	switch {
	case exhausted && !reset.IsZero():
		fmt.Fprintln(out, localization.T("background.exhaustedUntil", data))
	case exhausted:
		fmt.Fprintln(out, localization.T("background.exhausted", data))
	default:
		fmt.Fprintln(out, localization.T("background.otherAccount", data))
	}
	if !s.Idle {
		fmt.Fprintln(out, localization.T("background.stillWorking"))
	}
	option := "background.moveAny"
	if explicit != "" {
		option = "background.moveTo"
	}
	fmt.Fprintln(out, "  1  "+localization.T(option, data))
	fmt.Fprintln(out, "  2  "+localization.T("background.openThere", data))
	fmt.Fprint(out, localization.T("background.choose")+" ")
	answer, _ := bufio.NewReader(in).ReadString('\n')
	switch strings.TrimSpace(answer) {
	case "1":
		return true, nil
	case "2":
		return false, nil
	}
	return false, errors.New(localization.T("background.canceled"))
}

// noticeClaudeBackground tells how to return when the session that just ended
// was moved to the background. Claude's own hint works only in that account.
func noticeClaudeBackground(out io.Writer, sessions []claude.BackgroundSession, workspace string, now time.Time) {
	for _, s := range sessions {
		if s.Running && s.Workspace == workspace && now.Sub(s.CreatedAt) < 15*time.Second {
			fmt.Fprintln(out, localization.T("background.left", map[string]any{
				"Account": s.Profile, "Command": progName() + " claude attach " + s.ID,
			}))
			return
		}
	}
}
