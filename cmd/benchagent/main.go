// Command benchagent works on trial files inside the agent container, for the Hermes
// adapter on the host:
//
//	benchagent read <root> <path>...
//	benchagent diff <before> <after> <skipped path>...
//	benchagent sync <source> <destination>
//	benchagent find <marker file name>
//	benchagent remove <marker file name>
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
)

func run(args []string) error {
	var result any
	var err error
	switch {
	case len(args) >= 2 && args[0] == "read":
		result, err = adapters.ReadFiles(args[1], args[2:])
	case len(args) >= 3 && args[0] == "diff":
		result, err = adapters.DiffTrees(args[1], args[2], args[3:])
	case len(args) == 3 && args[0] == "sync":
		return adapters.SyncCredential(args[1], args[2])
	case len(args) == 2 && args[0] == "find":
		result, err = adapters.FindMarkerFiles("/", args[1])
	case len(args) == 2 && args[0] == "remove":
		return adapters.RemoveMarkerFiles("/", args[1])
	default:
		return errors.New("usage: benchagent read|diff|sync|find|remove ...")
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "benchagent:", err)
		os.Exit(1)
	}
}
