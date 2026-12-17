package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"example.com/synology-csi/internal/core"
)

func run(args []string) ([]byte, error) {
	fs := flag.NewFlagSet("synology-csi", flag.ContinueOnError)
	valuesRaw := fs.String("values", "", "Comma-separated non-negative integers")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	values, err := core.ParseValues(*valuesRaw)
	if err != nil {
		return nil, err
	}
	summary, err := core.Summarize("synology-csi", values)
	if err != nil {
		return nil, err
	}
	return json.Marshal(summary)
}

func main() {
	out, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}
	fmt.Println(string(out))
}
