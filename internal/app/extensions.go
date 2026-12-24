package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/IAPro-Community/nexus/internal/core/extensions"
	"github.com/charmbracelet/lipgloss"
)

func extensionsCmd(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: nexus extensions list|status|sync|rollback [--dry-run] [--apply TOKEN] [--json]")
	}
	cmd := args[0]
	fs := flag.NewFlagSet("extensions", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	dry := fs.Bool("dry-run", false, "preview without writing")
	token := fs.String("apply", "", "apply the reviewed preview token")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || (*dry && *token != "") {
		return extensions.ErrInvalid
	}
	req := extensions.Request{Operation: cmd, Token: *token}
	switch cmd {
	case "list", "status":
		if *token != "" {
			return extensions.ErrInvalid
		}
		req.Operation = "status"
	case "sync", "rollback":
	default:
		return extensions.ErrInvalid
	}
	var v extensions.View
	var err error
	if *token != "" {
		v, err = extensions.Apply(context.Background(), req)
	} else {
		v, err = extensions.Preview(req)
	}
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(v)
	}
	title := lipgloss.NewStyle().Bold(true)
	fmt.Println(title.Render(fmt.Sprintf("Extensions · %d packages · %d profiles · revision %d", len(v.Items), len(v.Targets), v.Revision)))
	if cmd == "list" {
		for _, item := range v.Items {
			fmt.Printf("%s\t%d variant(s)\n", item.ID, len(item.Variants))
		}
	} else {
		names := map[string]string{}
		for _, t := range v.Targets {
			names[t.ID] = t.Provider + ":" + t.Name
		}
		for _, a := range v.Actions {
			fmt.Printf("%s\t%s\t%s\n", names[a.Target], a.Item, a.Status)
		}
	}
	if v.Token != "" && req.Operation != "status" {
		fmt.Printf("nexus extensions %s --apply %s\n", cmd, v.Token)
	}
	return nil
}
