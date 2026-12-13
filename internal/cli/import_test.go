package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/importer"
	"github.com/kkamegawa/gh-repospec/internal/refresh"
)

func TestParseImportFlagsAcceptsPositionalRepository(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"octo/demo"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.repository != "octo/demo" || options.format != "yaml" {
		t.Fatalf("options = %#v", options)
	}
}

func TestParseImportFlagsAcceptsFlagsOnEitherSideOfPositional(t *testing.T) {
	t.Parallel()
	before, err := parseImportFlags([]string{"--format", "json", "octo/demo"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	after, err := parseImportFlags([]string{"octo/demo", "--format", "json"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatalf("before = %#v, after = %#v, want identical regardless of flag position", before, after)
	}
	if before.format != "json" {
		t.Fatalf("format = %q, want json", before.format)
	}
}

func TestParseImportFlagsRejectsPositionalAndDashRTogether(t *testing.T) {
	t.Parallel()
	_, err := parseImportFlags([]string{"octo/demo", "-R", "other/repo"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("parseImportFlags() unexpectedly accepted both a positional repository and -R")
	}
}

func TestParseImportFlagsRequiresARepository(t *testing.T) {
	t.Parallel()
	_, err := parseImportFlags([]string{"--format", "json"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("parseImportFlags() unexpectedly accepted no repository at all")
	}
}

func TestParseImportFlagsAcceptsDashRSubstitute(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"-R", "octo/demo"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.repository != "octo/demo" {
		t.Fatalf("repository = %q, want octo/demo", options.repository)
	}
}

func TestParseImportFlagsAcceptsSingleDashLongFlags(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"octo/demo", "-format", "json", "-into", "bootstrap.yaml", "-yes"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.format != "json" || options.into != "bootstrap.yaml" || !options.yes {
		t.Fatalf("options = %#v", options)
	}
}

func TestParseImportFlagsAcceptsSingleDashRepoSubstitute(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"-repo", "octo/demo"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.repository != "octo/demo" {
		t.Fatalf("repository = %q, want octo/demo", options.repository)
	}
}

func TestParseImportFlagsAcceptsEqualsFormWithSingleDash(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"octo/demo", "-format=json"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.format != "json" {
		t.Fatalf("format = %q, want json", options.format)
	}
}

func TestParseImportFlagsRecognizesHelpFlags(t *testing.T) {
	t.Parallel()
	for _, help := range []string{"-h", "-help", "--help"} {
		_, err := parseImportFlags([]string{"octo/demo", help}, &bytes.Buffer{})
		if !errors.Is(err, flag.ErrHelp) {
			t.Fatalf("parseImportFlags(%q) error = %v, want flag.ErrHelp", help, err)
		}
	}
}

func TestParseImportFlagsRejectsInvalidFormat(t *testing.T) {
	t.Parallel()
	_, err := parseImportFlags([]string{"octo/demo", "--format", "text"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("parseImportFlags() unexpectedly accepted --format text")
	}
}

func TestParseImportFlagsRejectsYesWithoutInto(t *testing.T) {
	t.Parallel()
	_, err := parseImportFlags([]string{"octo/demo", "--yes"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("parseImportFlags() unexpectedly accepted --yes without --into")
	}
}

func TestParseImportFlagsAcceptsIntoAndYes(t *testing.T) {
	t.Parallel()
	options, err := parseImportFlags([]string{"octo/demo", "--into", "bootstrap.yaml", "--yes"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if options.into != "bootstrap.yaml" || !options.yes {
		t.Fatalf("options = %#v", options)
	}
}

func TestParseImportFlagsRejectsUnknownFlag(t *testing.T) {
	t.Parallel()
	_, err := parseImportFlags([]string{"octo/demo", "--bogus"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("parseImportFlags() unexpectedly accepted an unknown flag")
	}
}

func TestParseOwnerRepoValidatesShape(t *testing.T) {
	t.Parallel()
	if _, err := parseOwnerRepo("octo/demo"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"octo", "octo/", "/demo", "octo/demo/extra", "oc to/demo"} {
		if _, err := parseOwnerRepo(bad); err == nil {
			t.Fatalf("parseOwnerRepo(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestWriteImportDocumentYAMLAndJSON(t *testing.T) {
	t.Parallel()
	cfg := config.Config{SchemaVersion: 1, Repository: config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public"}}

	var yamlOut bytes.Buffer
	if err := writeImportDocument(&yamlOut, cfg, "yaml"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(yamlOut.String(), "owner: octo") {
		t.Fatalf("YAML output = %s, want owner field", yamlOut.String())
	}

	var jsonOut bytes.Buffer
	if err := writeImportDocument(&jsonOut, cfg, "json"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(jsonOut.String(), `"owner": "octo"`) {
		t.Fatalf("JSON output = %s, want owner field", jsonOut.String())
	}
}

func TestResolveIntoFormatDetectsAndValidatesAgreement(t *testing.T) {
	t.Parallel()
	yamlBytes := []byte("schemaVersion: 1\n")
	jsonBytes := []byte(`{"schemaVersion":1}`)

	format, err := resolveIntoFormat(importOptions{format: "yaml"}, yamlBytes)
	if err != nil || format != refresh.FormatYAML {
		t.Fatalf("format = %v, err = %v, want FormatYAML", format, err)
	}
	format, err = resolveIntoFormat(importOptions{format: "yaml"}, jsonBytes)
	if err != nil || format != refresh.FormatJSON {
		t.Fatalf("format = %v, err = %v, want FormatJSON detected even though --format defaulted to yaml", format, err)
	}
	if _, err := resolveIntoFormat(importOptions{format: "json"}, yamlBytes); err == nil {
		t.Fatal("resolveIntoFormat() unexpectedly accepted --format json against a non-JSON file")
	}
}

func TestIsTerminalIsFalseForNonFileReaders(t *testing.T) {
	t.Parallel()
	if isTerminal(strings.NewReader("y\n")) {
		t.Fatal("isTerminal() = true for an in-memory reader, want false")
	}
}

func TestPrintRefreshPlanListsEveryChangeKind(t *testing.T) {
	t.Parallel()
	plan := refresh.Plan{
		Scalars: []refresh.ScalarChange{{Path: "repository.description"}},
		Collections: []refresh.CollectionChange{{
			Path:       "labels",
			Updated:    []refresh.EntryUpdate{{Key: "bug"}},
			Added:      []refresh.EntryAddition{{Key: "enhancement"}},
			NotApplied: []string{"stale"},
		}},
		Policies: &refresh.SequenceChange[config.ActionsPolicyConfig]{UpdatedKeys: []string{"lock"}, AddedKeys: []string{"audit"}},
		Tags:     &refresh.SequenceChange[config.AutomationTagConfig]{UpdatedKeys: []string{"tag-1"}, AddedKeys: []string{"new"}},
	}
	var out bytes.Buffer
	if err := printRefreshPlan(&out, plan); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"UPDATE repository.description", "UPDATE labels[bug]", "ADD labels[enhancement]", "NOT APPLIED labels[stale]", "UPDATE actions.policies[lock]", "ADD actions.policies[audit]", "UPDATE agents.automationTags[tag-1]", "ADD agents.automationTags[new]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("output = %q, want it to contain %q", got, want)
		}
	}
}

// TestExecuteImportIntoRefusesPromptOnNonInteractiveInputWithoutYes guards
// the case a script or CI job hits: stdin is not a terminal (isTerminal
// only ever recognizes *os.File, so any test double reader counts as
// non-interactive, matching a piped or redirected stdin in production).
// Without --yes, --into must fail with a message naming --yes rather than
// silently reading whatever bytes happen to be on the wire, or hanging.
func TestExecuteImportIntoRefusesPromptOnNonInteractiveInputWithoutYes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "bootstrap.yaml")
	original := "schemaVersion: 1\n" +
		"repository:\n" +
		"  owner: octo\n" +
		"  name: demo\n" +
		"  visibility: public\n" +
		"  description: old\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	newDescription := "new"
	result := importer.Result{Config: config.Config{
		SchemaVersion: 1,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public", Description: &newDescription},
	}}

	var stdout, stderr bytes.Buffer
	err := executeImportInto(result, importOptions{into: path}, strings.NewReader("y\n"), &stdout, &stderr)
	if err == nil {
		t.Fatal("executeImportInto() unexpectedly succeeded on non-interactive input without --yes")
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("error = %q, want it to name --yes", err)
	}
	unchanged, readErr := os.ReadFile(path) //nolint:gosec // path is this test's own t.TempDir() file, not user input
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(unchanged) != original {
		t.Fatalf("file = %q, want unchanged when the prompt is refused", unchanged)
	}
}

func TestConfirmAcceptsYAndYesDeclinesEverythingElseIncludingEOF(t *testing.T) {
	t.Parallel()
	accept := []string{"y", "Y", "yes", "YES"}
	for _, input := range accept {
		ok, err := confirm(strings.NewReader(input+"\n"), &bytes.Buffer{}, "Proceed?")
		if err != nil || !ok {
			t.Fatalf("confirm(%q) = (%v, %v), want (true, nil)", input, ok, err)
		}
	}
	decline := []string{"n", "no", "", "maybe"}
	for _, input := range decline {
		ok, err := confirm(strings.NewReader(input+"\n"), &bytes.Buffer{}, "Proceed?")
		if err != nil || ok {
			t.Fatalf("confirm(%q) = (%v, %v), want (false, nil)", input, ok, err)
		}
	}
	// EOF (no input at all) must decline, not error or hang.
	ok, err := confirm(strings.NewReader(""), &bytes.Buffer{}, "Proceed?")
	if err != nil || ok {
		t.Fatalf("confirm(EOF) = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestExecuteImportIntoYesSkipsPrompt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "bootstrap.yaml")
	original := "schemaVersion: 1\nrepository:\n  owner: octo\n  name: demo\n  visibility: public\n  description: old\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	newDescription := "new"
	result := importer.Result{Config: config.Config{
		SchemaVersion: 1,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public", Description: &newDescription},
	}}

	var stdout, stderr bytes.Buffer
	// No stdin input at all: --yes must skip the prompt entirely.
	if err := executeImportInto(result, importOptions{into: path, yes: true}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	refreshed, err := os.ReadFile(path) //nolint:gosec // path is this test's own t.TempDir() file, not user input
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(refreshed), "description: new") {
		t.Fatalf("file = %s, want description refreshed", refreshed)
	}
}

func TestExecuteImportIntoNoopReportsNoChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "bootstrap.yaml")
	original := "schemaVersion: 1\nrepository:\n  owner: octo\n  name: demo\n  visibility: public\n  description: same\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	same := "same"
	result := importer.Result{Config: config.Config{
		SchemaVersion: 1,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public", Description: &same},
	}}

	var stdout, stderr bytes.Buffer
	if err := executeImportInto(result, importOptions{into: path}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "no changes") {
		t.Fatalf("stdout = %q, want a no-changes report", stdout.String())
	}
}

func executeImportInto(result importer.Result, options importOptions, stdin io.Reader, stdout, stderr io.Writer) error {
	destination, err := readRepositoryRefresh(options)
	if err != nil {
		return err
	}
	return destination.refresh(result, options, stdin, stdout, stderr)
}

func TestRepositoryImportVersionOptions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"octo/demo"}, 1},
		{[]string{"octo/demo", "--schema-version", "2"}, 2},
		{[]string{"octo/demo", "--schema-version", "3"}, 0},
		{[]string{"octo/demo", "--schema-version", "2", "--into", "file.yaml"}, 0},
	} {
		options, err := parseImportFlags(tc.args, io.Discard)
		if tc.want == 0 {
			if err == nil {
				t.Errorf("%v unexpectedly accepted", tc.args)
			}
			continue
		}
		if err != nil || options.schemaVersion != tc.want {
			t.Errorf("%v: version %d, error %v; want version %d", tc.args, options.schemaVersion, err, tc.want)
		}
	}
}

func TestRepositoryCommandsRejectPersonalFileBeforeAuthentication(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "personal.yaml")
	if err := os.WriteFile(path, []byte("schemaVersion: 2\nscope: personal\naccount: octo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadEngine(path); err == nil || !strings.Contains(err.Error(), "account not found") {
		t.Fatalf("repository plan/apply rejected personal file with %v", err)
	}
	options := importOptions{repository: "octo/demo", into: path}
	if err := executeImport(context.Background(), options, strings.NewReader(""), io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "account not found") {
		t.Fatalf("repository import rejected personal destination with %v", err)
	}
}

func TestRepositoryRefreshKeepsV2ScopeAndComment(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "repository.yaml")
	original := "schemaVersion: 2\nscope: repository # keep\nrepository:\n  owner: octo\n  name: demo\n  visibility: public\n  description: old\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	description := "new"
	result := importer.Result{Config: config.Config{
		SchemaVersion: 1,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public", Description: &description},
	}}
	if err := executeImportInto(result, importOptions{into: path, yes: true}, strings.NewReader(""), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path) //nolint:gosec // temporary test file
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(original, "description: old", "description: new", 1); string(got) != want {
		t.Errorf("refreshed file = %q, want %q", got, want)
	}
}
