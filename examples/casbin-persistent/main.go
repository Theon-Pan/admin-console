package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	fileadapter "github.com/casbin/casbin/v3/persist/file-adapter"
	stringadapter "github.com/casbin/casbin/v3/persist/string-adapter"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

//go:embed conf/model.conf conf/policy.csv
var defaults embed.FS

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) (result error) {
	flags := flag.NewFlagSet("casbin-persistent", flag.ContinueOnError)
	backend := flags.String("backend", "file", "policy storage: file or postgres")
	path := flags.String("file", "policy.csv", "writable policy file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	commands := flags.Args()
	if len(commands) == 0 {
		return errors.New("use seed, list, objects USER, add SUBJECT OBJECT ACTION, or remove SUBJECT OBJECT ACTION")
	}
	switch commands[0] {
	case "seed", "list":
		if len(commands) != 1 {
			return fmt.Errorf("%s takes no arguments", commands[0])
		}
	case "objects":
		if len(commands) != 2 {
			return errors.New("objects requires USER")
		}
	case "add", "remove":
		if len(commands) != 4 {
			return fmt.Errorf("%s requires SUBJECT OBJECT ACTION", commands[0])
		}
	default:
		return fmt.Errorf("unknown command %q", commands[0])
	}

	modelData, err := defaults.ReadFile("conf/model.conf")
	if err != nil {
		return err
	}
	m, err := model.NewModelFromString(string(modelData))
	if err != nil {
		return fmt.Errorf("load model: %w", err)
	}

	var e *casbin.SyncedEnforcer
	switch *backend {
	case "file":
		file, err := os.OpenFile(*path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			if err := file.Close(); err != nil {
				return fmt.Errorf("close new policy file: %w", err)
			}
		} else if !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("create policy file: %w", err)
		}
		e, err = casbin.NewSyncedEnforcer(m, fileadapter.NewAdapter(*path))
		if err != nil {
			return fmt.Errorf("load file policies: %w", err)
		}
		// The file adapter requires SavePolicy; it cannot save individual changes.
		e.EnableAutoSave(false)
	case "postgres":
		dsn := os.Getenv("CASBIN_DATABASE_URL")
		if dsn == "" {
			return errors.New("CASBIN_DATABASE_URL must specify an existing PostgreSQL database")
		}
		adapter, err := gormadapter.NewAdapter("postgres", dsn, true)
		if err != nil {
			return fmt.Errorf("open PostgreSQL adapter: %w", err)
		}
		defer func() { result = errors.Join(result, adapter.Close()) }()
		e, err = casbin.NewSyncedEnforcer(m, adapter)
		if err != nil {
			return fmt.Errorf("load PostgreSQL policies: %w", err)
		}
	default:
		return fmt.Errorf("unknown backend %q", *backend)
	}

	switch commands[0] {
	case "seed":
		if err := seed(e, modelData); err != nil {
			return err
		}
	case "add", "remove":
		var changed bool
		if commands[0] == "add" {
			changed, err = e.AddPolicy(commands[1], commands[2], commands[3])
		} else {
			changed, err = e.RemovePolicy(commands[1], commands[2], commands[3])
		}
		if err != nil {
			return fmt.Errorf("%s policy: %w", commands[0], err)
		}
		if *backend == "file" && changed {
			if err := e.SavePolicy(); err != nil {
				return fmt.Errorf("save file policies: %w", err)
			}
		}
		_, err = fmt.Fprintf(out, "changed: %t\n", changed)
		return err
	case "list":
		policies, err := e.GetPolicy()
		if err != nil {
			return err
		}
		roles, err := e.GetGroupingPolicy()
		if err != nil {
			return err
		}
		for _, row := range policies {
			if _, err := fmt.Fprintf(out, "p: %q\n", row); err != nil {
				return err
			}
		}
		for _, row := range roles {
			if _, err := fmt.Fprintf(out, "g: %q\n", row); err != nil {
				return err
			}
		}
		return nil
	case "objects":
		e.GetLock().RLock()
		rules, err := e.GetImplicitResourcesForUser(commands[1])
		e.GetLock().RUnlock()
		if err != nil {
			return err
		}
		seen := make(map[string]bool)
		for _, rule := range rules {
			if len(rule) < 2 {
				return errors.New("invalid policy: missing object")
			}
			if !seen[rule[1]] {
				seen[rule[1]] = true
				if _, err := fmt.Fprintln(out, rule[1]); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if *backend == "file" {
		if err := e.SavePolicy(); err != nil {
			return fmt.Errorf("save file policies: %w", err)
		}
	}
	_, err = fmt.Fprintln(out, "Seed policies added.")
	return err
}

func seed(e *casbin.SyncedEnforcer, modelData []byte) error {
	policyData, err := defaults.ReadFile("conf/policy.csv")
	if err != nil {
		return err
	}
	m, err := model.NewModelFromString(string(modelData))
	if err != nil {
		return err
	}
	initial, err := casbin.NewEnforcer(m, stringadapter.NewAdapter(string(policyData)))
	if err != nil {
		return fmt.Errorf("load embedded seed policies: %w", err)
	}
	policies, err := initial.GetPolicy()
	if err != nil {
		return err
	}
	roles, err := initial.GetGroupingPolicy()
	if err != nil {
		return err
	}
	for _, row := range policies {
		if _, err := e.AddPolicy(row); err != nil {
			return fmt.Errorf("add seed policy: %w", err)
		}
	}
	for _, row := range roles {
		if _, err := e.AddGroupingPolicy(row); err != nil {
			return fmt.Errorf("add seed role: %w", err)
		}
	}
	return nil
}
