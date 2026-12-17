package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/KrystianMarek/synology-csi/internal/patchaudit"
)

func run(args []string) ([]byte, int, error) {
	fs := flag.NewFlagSet("synology-csi-audit", flag.ContinueOnError)
	rootDir := fs.String("root", ".", "Repository root directory containing Dockerfile and patches/")
	if err := fs.Parse(args); err != nil {
		return nil, 2, err
	}

	report, err := patchaudit.AuditDir(*rootDir)
	if err != nil {
		return nil, 2, err
	}

	out, err := json.Marshal(report)
	if err != nil {
		return nil, 2, err
	}
	if report.Status != "ok" {
		return out, 1, nil
	}
	return out, 0, nil
}

func main() {
	out, code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(code)
	}
	fmt.Println(string(out))
	if code != 0 {
		os.Exit(code)
	}
}
