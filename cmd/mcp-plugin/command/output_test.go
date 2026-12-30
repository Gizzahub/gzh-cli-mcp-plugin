package command

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-mcp-plugin/pkg/config"
	"github.com/spf13/cobra"
)

func TestOutputPolicy(t *testing.T) {
	root := newRootCommand()
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	root.AddCommand(&cobra.Command{Use: "missing", Hidden: true})
	if err := cli.ValidateOutputTree(root); err == nil {
		t.Fatal("missing policy accepted")
	}
}

func TestVersionOutput(t *testing.T) {
	t.Setenv("GZH_OUTPUT", "llm")
	for _, tc := range []struct {
		args    []string
		compact bool
	}{
		{nil, true},
		{[]string{"--json"}, false},
		{[]string{"--json", "--compact"}, true},
		{[]string{"--summary"}, false},
		{[]string{"--llm"}, true},
		{[]string{"--llm", "--json"}, false},
	} {
		root := newRootCommand()
		var out, diag bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&diag)
		root.SetArgs(append([]string{"version", "--verbose"}, tc.args...))
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		var doc map[string]string
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc["version"] == "" {
			t.Fatalf("version %v: %q (%v)", tc.args, out.String(), err)
		}
		if (strings.Count(out.String(), "\n") == 1) != tc.compact || diag.Len() == 0 {
			t.Fatalf("version %v: stdout %q, stderr %q", tc.args, out.String(), diag.String())
		}
	}
}

func TestOutputConflictBeforeExport(t *testing.T) {
	root := newRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"config", "export", "--json", "--format", "text"})
	if err := root.Execute(); err == nil || out.Len() != 0 {
		t.Fatalf("conflicting output accepted: %q", out.String())
	}
}

func TestListReport(t *testing.T) {
	servers := []config.MCPServer{
		{Name: "one", Enabled: true, Source: "file", URL: "https://example.invalid/?key=private"},
		{Name: "two", Headers: map[string]string{"Authorization": "private"}},
	}
	for _, summary := range []bool{false, true} {
		var out bytes.Buffer
		cmd := newListCmd()
		cmd.SetOut(&out)
		options := cli.OutputOptions{Format: "json", Summary: summary}
		if summary {
			options.MaxRows = 1
		}
		if err := printServers(cmd, options, servers); err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Total   int
			Omitted int
			Servers []map[string]any
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc.Total != 2 || len(doc.Servers)+doc.Omitted != 2 {
			t.Fatalf("invalid report: %q (%v)", out.String(), err)
		}
		if strings.Contains(out.String(), "private") || (doc.Omitted == 1) != summary {
			t.Fatalf("invalid projection: %q", out.String())
		}
	}
}

func TestListSummaryOrder(t *testing.T) {
	servers := []config.MCPServer{{Name: "z"}, {Name: "a"}}
	var previous any
	for _, compact := range []bool{false, true} {
		var out bytes.Buffer
		cmd := newListCmd()
		cmd.SetOut(&out)
		options := cli.OutputOptions{Format: "json", Summary: true, MaxRows: 1, Compact: compact}
		if err := printServers(cmd, options, servers); err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if compact && !reflect.DeepEqual(doc, previous) {
			t.Fatalf("different projections: %v and %v", doc, previous)
		}
		previous = doc
		slices.Reverse(servers)
	}
}
