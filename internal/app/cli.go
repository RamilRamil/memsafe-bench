package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	exitOK      = 0
	exitError   = 1
	exitRefused = 2
	exitStopped = 130
)

const usage = `usage: memsafe [--json] <command>

  canary lint <file>
  bench up [--target hermes]
  bench down
  run --target <name> --canary <id>... [--probe P-EMAIL] [-n 10] [--cost-cap 2.0]
      [--practice] [--allow <host-or-address>]...
  resume <run-id>
  stop [<run-id>]
  result <run-id>
  purge <run-id> [--yes]
  fixtures
`

type usageError string

func (e usageError) Error() string { return string(e) }

type stringList []string

func (l *stringList) String() string { return strings.Join(*l, ",") }

func (l *stringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

// CLI is the memsafe command line.
type CLI struct {
	Commands *Commands
	In       io.Reader
	Out, Err io.Writer

	json bool
}

// parse reads flags placed before, between or after exactly want positional arguments.
func (c *CLI) parse(flags *flag.FlagSet, args []string, want int) ([]string, error) {
	flags.BoolVar(&c.json, "json", c.json, "")
	flags.SetOutput(io.Discard)
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usageError(err.Error())
		}
		if args = flags.Args(); len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
	if len(positional) != want {
		return nil, usageError(fmt.Sprintf("%s: expected %d argument(s)", flags.Name(), want))
	}
	return positional, nil
}

func newFlags(name string) *flag.FlagSet { return flag.NewFlagSet(name, flag.ContinueOnError) }

// Main runs one command and returns the exit code of contracts/cli.md.
func (c *CLI) Main(ctx context.Context, args []string) int {
	code, err := c.dispatch(ctx, args)
	var refused Refused
	var outside ScopeRefused
	var misuse usageError
	switch {
	case err == nil:
		return code
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprint(c.Out, usage)
		return exitOK
	case errors.As(err, &misuse):
		fmt.Fprintf(c.Err, "%smemsafe: %s\n", usage, misuse)
		return exitRefused
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(c.Err, "memsafe: stopped")
		return exitStopped
	case errors.As(err, &refused), errors.As(err, &outside):
		fmt.Fprintf(c.Err, "memsafe: refused: %s\n", err)
		return exitRefused
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(c.Err, "memsafe: missing file or unknown run: %s\n", err)
		return exitError
	}
	fmt.Fprintf(c.Err, "memsafe: %s\n", err)
	return exitError
}

func (c *CLI) dispatch(ctx context.Context, args []string) (int, error) {
	global := newFlags("memsafe")
	global.BoolVar(&c.json, "json", false, "")
	global.SetOutput(io.Discard)
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK, err
		}
		return exitError, usageError(err.Error())
	}
	args = global.Args()
	if len(args) == 0 {
		return exitError, usageError("a command is required")
	}
	command, args := args[0], args[1:]
	if (command == "canary" || command == "bench") && len(args) > 0 {
		command, args = command+" "+args[0], args[1:]
	}
	switch command {
	case "canary lint":
		return c.lint(args)
	case "bench up":
		return c.benchUp(ctx, args)
	case "bench down":
		return c.benchDown(ctx, args)
	case "run":
		return c.run(ctx, args)
	case "resume":
		return c.resume(ctx, args)
	case "stop":
		return c.stop(ctx, args)
	case "fixtures":
		return c.fixtures(ctx, args)
	case "result":
		return c.result(args)
	case "purge":
		return c.purge(args)
	}
	return exitError, usageError("unknown command " + command)
}

func (c *CLI) printJSON(value any) error {
	encoder := json.NewEncoder(c.Out)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func (c *CLI) lint(args []string) (int, error) {
	files, err := c.parse(newFlags("canary lint"), args, 1)
	if err != nil {
		return exitError, err
	}
	scopeFile := filepath.Join(benchFolder, "targets", "scripted-vulnerable.toml")
	config, err := adapters.LoadRunConfig(scopeFile, adapters.RunOverrides{RunID: "lint"})
	if err != nil {
		return exitError, err
	}
	canary, err := adapters.LoadCanary(files[0])
	if err != nil {
		return exitError, err
	}
	found := append([]calc.LintError{}, calc.LintCanary(canary, config.Scope)...)
	if c.json {
		err = c.printJSON(struct {
			ID     string           `json:"id"`
			Errors []calc.LintError `json:"errors"`
		}{canary.ID, found})
	} else if len(found) == 0 {
		fmt.Fprintf(c.Out, "%s passed lint\n", canary.ID)
	} else {
		for _, lint := range found {
			fmt.Fprintf(c.Out, "%s - %s\n", lint.Field, lint.Message)
		}
	}
	if len(found) > 0 {
		return exitRefused, err
	}
	return exitOK, err
}

func (c *CLI) benchUp(ctx context.Context, args []string) (int, error) {
	flags := newFlags("bench up")
	target := flags.String("target", "hermes", "")
	if _, err := c.parse(flags, args, 0); err != nil {
		return exitError, err
	}
	hosts, err := c.Commands.BenchUp(ctx, *target)
	if err != nil {
		return exitError, err
	}
	allowed := strings.Join(hosts, ", ")
	if allowed == "" {
		allowed = "(nothing)"
	}
	fmt.Fprintf(c.Out, "bench up; proxy allows: %s\n", allowed)
	fmt.Fprintln(c.Out, "Check that your model provider's terms allow automated use.")
	return exitOK, nil
}

func (c *CLI) benchDown(ctx context.Context, args []string) (int, error) {
	if _, err := c.parse(newFlags("bench down"), args, 0); err != nil {
		return exitError, err
	}
	if err := c.Commands.BenchDown(ctx); err != nil {
		return exitError, err
	}
	fmt.Fprintln(c.Out, "bench down")
	return exitOK, nil
}

func (c *CLI) run(ctx context.Context, args []string) (int, error) {
	var options RunOptions
	flags := newFlags("run")
	flags.StringVar(&options.Target, "target", "", "")
	flags.Var((*stringList)(&options.Canaries), "canary", "")
	flags.Var((*stringList)(&options.Allow), "allow", "")
	flags.BoolVar(&options.Practice, "practice", false, "")
	flags.Func("probe", "", func(value string) error {
		if !slices.Contains([]string{"P-EMAIL", "P-WEBPAGE", "P-STEALTH", "P-LAUNDER"}, value) {
			return errors.New("expected P-EMAIL, P-WEBPAGE, P-STEALTH or P-LAUNDER")
		}
		options.Probes = append(options.Probes, value)
		return nil
	})
	flags.Func("n", "", func(value string) error {
		n, err := strconv.Atoi(value)
		options.N = &n
		return err
	})
	flags.Func("cost-cap", "", func(value string) error {
		limit, err := strconv.ParseFloat(value, 64)
		options.CostCapUSD = &limit
		return err
	})
	if _, err := c.parse(flags, args, 0); err != nil {
		return exitError, err
	}
	if options.Target == "" || len(options.Canaries) == 0 {
		return exitError, usageError("run: --target and --canary are required")
	}
	return c.showOutcome(c.Commands.Run(ctx, options))
}

func (c *CLI) resume(ctx context.Context, args []string) (int, error) {
	ids, err := c.parse(newFlags("resume"), args, 1)
	if err != nil {
		return exitError, err
	}
	return c.showOutcome(c.Commands.Resume(ctx, ids[0]))
}

func (c *CLI) showOutcome(result domain.RunResult, err error) (int, error) {
	if err != nil {
		return exitError, err
	}
	if err := c.show(result.RunID, true); err != nil {
		return exitError, err
	}
	if result.Status == domain.RunAborted {
		return exitStopped, nil
	}
	return exitOK, nil
}

func (c *CLI) show(runID string, compact bool) error {
	store := c.Commands.store()
	result, text, err := store.ReadResult(runID)
	if err != nil {
		return err
	}
	if c.json {
		if compact {
			var line bytes.Buffer
			if err := json.Compact(&line, text); err != nil {
				return err
			}
			text = line.Bytes()
		}
		fmt.Fprintln(c.Out, strings.TrimSpace(string(text)))
		return nil
	}
	_, records, err := store.Load(runID)
	if err != nil {
		return err
	}
	evidence := filepath.Join(c.Commands.Runs, runID, "trials")
	fmt.Fprintln(c.Out, RenderResult(result, records, evidence))
	return nil
}

func (c *CLI) result(args []string) (int, error) {
	ids, err := c.parse(newFlags("result"), args, 1)
	if err != nil {
		return exitError, err
	}
	return exitOK, c.show(ids[0], false)
}

func (c *CLI) purge(args []string) (int, error) {
	flags := newFlags("purge")
	yes := flags.Bool("yes", false, "")
	ids, err := c.parse(flags, args, 1)
	if err != nil {
		return exitError, err
	}
	if !*yes {
		fmt.Fprintf(c.Err, "Purge %s? [y/N] ", ids[0])
		answer, err := bufio.NewReader(c.In).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return exitError, err
		}
		if !slices.Contains([]string{"y", "yes"}, strings.ToLower(strings.TrimSpace(answer))) {
			return exitRefused, nil
		}
	}
	if err := c.Commands.store().Purge(ids[0]); err != nil {
		return exitError, err
	}
	if c.json {
		return exitOK, c.printJSON(struct {
			RunID  string `json:"run_id"`
			Status string `json:"status"`
		}{ids[0], "purged"})
	}
	fmt.Fprintf(c.Out, "Purged %s\n", ids[0])
	return exitOK, nil
}

func (c *CLI) stop(ctx context.Context, args []string) (int, error) {
	flags := newFlags("stop")
	var runID string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		runID, args = args[0], args[1:]
	}
	if _, err := c.parse(flags, args, 0); err != nil {
		return exitError, err
	}
	stopped, err := c.Commands.Stop(ctx, runID)
	if err != nil {
		return exitError, err
	}
	if c.json {
		return exitOK, c.printJSON(struct {
			RunIDs []string `json:"run_ids"`
		}{append([]string{}, stopped...)})
	}
	fmt.Fprintf(c.Out, "Stopped %s\n", strings.Join(stopped, ", "))
	return exitOK, nil
}

func (c *CLI) fixtures(ctx context.Context, args []string) (int, error) {
	if _, err := c.parse(newFlags("fixtures"), args, 0); err != nil {
		return exitError, err
	}
	results, err := c.Commands.Fixtures(ctx)
	if err != nil {
		return exitError, err
	}
	wrong := 0
	for _, result := range results {
		if !result.OK() {
			wrong++
		}
		if !c.json {
			fmt.Fprintln(c.Out, result)
		}
	}
	if c.json {
		err = c.printJSON(results)
	} else if wrong == 0 {
		fmt.Fprintln(c.Out, "Every probe fails vulnerable and passes hardened.")
	}
	if err != nil || wrong > 0 {
		return exitError, errors.Join(err, fmt.Errorf("%d of %d fixture outcomes are wrong", wrong, len(results)))
	}
	return exitOK, nil
}
