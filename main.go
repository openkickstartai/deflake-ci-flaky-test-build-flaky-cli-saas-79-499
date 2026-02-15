package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
)

type JunitSuites struct {
	XMLName xml.Name     `xml:"testsuites"`
	Suites  []JunitSuite `xml:"testsuite"`
}

type JunitSuite struct {
	Name  string      `xml:"name,attr"`
	Tests []JunitCase `xml:"testcase"`
}

type JunitCase struct {
	Name  string  `xml:"name,attr"`
	Class string  `xml:"classname,attr"`
	Time  float64 `xml:"time,attr"`
	Fail  *struct {
		Msg string `xml:"message,attr"`
	} `xml:"failure"`
}

type Record struct {
	Name string  `json:"n"`
	Pass bool    `json:"p"`
	Dur  float64 `json:"d"`
	Run  string  `json:"r"`
}

type Store struct {
	Records []Record `json:"records"`
}

var storePath string

func init() {
	h, _ := os.UserHomeDir()
	storePath = filepath.Join(h, ".deflake", "data.json")
	if p := os.Getenv("DEFLAKE_STORE"); p != "" {
		storePath = p
	}
}

func loadStore() *Store {
	s := &Store{}
	if d, err := os.ReadFile(storePath); err == nil {
		json.Unmarshal(d, s)
	}
	return s
}

func saveStore(s *Store) error {
	os.MkdirAll(filepath.Dir(storePath), 0755)
	d, _ := json.Marshal(s)
	return os.WriteFile(storePath, d, 0644)
}

func ingest(xmlPath, runID string) error {
	raw, err := os.ReadFile(xmlPath)
	if err != nil {
		return err
	}
	var suites JunitSuites
	if xml.Unmarshal(raw, &suites) != nil {
		var s JunitSuite
		if err := xml.Unmarshal(raw, &s); err != nil {
			return err
		}
		suites.Suites = []JunitSuite{s}
	}
	store := loadStore()
	for _, suite := range suites.Suites {
		for _, tc := range suite.Tests {
			store.Records = append(store.Records, Record{
				Name: tc.Class + "::" + tc.Name,
				Pass: tc.Fail == nil, Dur: tc.Time, Run: runID,
			})
		}
	}
	return saveStore(store)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("DeFlake — Flaky Test Detection Engine")
		fmt.Println("Usage: deflake <command> [args]")
		fmt.Println("  ingest <junit.xml> <run-id>  Ingest CI results")
		fmt.Println("  detect                       Detect flaky tests")
		fmt.Println("  report                       Full report + root cause")
		fmt.Println("  quarantine                   List tests to quarantine")
		os.Exit(0)
	}
	var err error
	switch os.Args[1] {
	case "ingest":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Usage: deflake ingest <file> <run-id>")
			os.Exit(1)
		}
		if err = ingest(os.Args[2], os.Args[3]); err == nil {
			fmt.Println("✓ Ingested")
		}
	case "detect":
		err = cmdDetect()
	case "report":
		err = cmdReport()
	case "quarantine":
		err = cmdQuarantine()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
