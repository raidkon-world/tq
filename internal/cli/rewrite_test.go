package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpMentionsInPlace(t *testing.T) {
	code, out, _ := runTQ(t, "", "--help")
	if code != 0 || !strings.Contains(out, "--in-place") || !strings.Contains(out, "-i,") || !strings.Contains(out, "JSONC") {
		t.Fatalf("%d %s", code, out)
	}
}

func TestTOMLOutputRewriteKeepsComments(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	src := "# keep this comment\ntitle = \"demo\"\n# port comment\nport = 8080\n"
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err := runTQ(t, "", "--toml-output", ".", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	if out != src {
		t.Fatalf("identity rewrite changed file:\n%s", out)
	}
	code, out, err = runTQ(t, "", "--toml-output", ".port = 9090", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	for _, want := range []string{"# keep this comment", "# port comment", "port = 9090", `title = "demo"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "8080.0") {
		t.Fatalf("integer became float:\n%s", out)
	}
}

func TestYAMLOutputRewriteKeepsComments(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	src := "# keep this comment\ntitle: demo\n# port comment\nport: 8080\n"
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err := runTQ(t, "", "--yaml-output", ".", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	if out != src {
		t.Fatalf("identity rewrite changed file:\n%s", out)
	}
	code, out, err = runTQ(t, "", "--yaml-output", ".port = 9090", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	for _, want := range []string{"# keep this comment", "# port comment", "port: 9090"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestStdinTOMLYAMLRewriteKeepsComments(t *testing.T) {
	tomlSrc := "# c\nport = 8080\n"
	code, out, err := runTQ(t, tomlSrc, "--toml-input", "--toml-output", ".")
	if code != 0 || out != tomlSrc {
		t.Fatalf("%d %q %s", code, out, err)
	}
	yamlSrc := "# c\nport: 8080\n"
	code, out, err = runTQ(t, yamlSrc, "--yaml-input", "--output-format", "yaml", ".port = 1")
	if code != 0 || !strings.Contains(out, "# c") || !strings.Contains(out, "port: 1") {
		t.Fatalf("%d %q %s", code, out, err)
	}
}

func TestInPlaceTOMLAndYAML(t *testing.T) {
	dir := t.TempDir()
	tomlPath := filepath.Join(dir, "a.toml")
	yamlPath := filepath.Join(dir, "a.yml")
	if err := os.WriteFile(tomlPath, []byte("# t\nport = 8080\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(yamlPath, []byte("# y\nport: 8080\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err := runTQ(t, "", "-i", ".port = 9090", tomlPath, yamlPath)
	if code != 0 || out != "" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	got, _ := os.ReadFile(tomlPath)
	if !strings.Contains(string(got), "# t") || !strings.Contains(string(got), "port = 9090") {
		t.Fatalf("toml: %s", got)
	}
	got, _ = os.ReadFile(yamlPath)
	if !strings.Contains(string(got), "# y") || !strings.Contains(string(got), "port: 9090") {
		t.Fatalf("yaml: %s", got)
	}
}

func TestInPlaceJSONAndCSV(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "a.json")
	csvPath := filepath.Join(dir, "a.csv")
	if err := os.WriteFile(jsonPath, []byte("{\"port\":8080}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(csvPath, []byte("name,port\napp,8080\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, _, err := runTQ(t, "", "--in-place", ".port = 9090", jsonPath)
	if code != 0 {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(jsonPath)
	if !strings.Contains(string(got), "9090") {
		t.Fatalf("json: %s", got)
	}
	code, _, err = runTQ(t, "", "-i", "--csv-output", `.[0].port = "9090"`, csvPath)
	if code != 0 {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(csvPath)
	if !strings.Contains(string(got), "9090") {
		t.Fatalf("csv: %s", got)
	}
}

func TestInPlaceUsageErrors(t *testing.T) {
	code, _, err := runTQ(t, "port = 1\n", "-i", "--toml-input", ".")
	if code != 2 || !strings.Contains(err, "requires at least one file") {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-i", "-n", ".")
	if code != 2 || !strings.Contains(err, "--null-input") {
		t.Fatalf("%d %s", code, err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.toml")
	_ = os.WriteFile(path, []byte("port = 1\n"), 0644)
	code, _, err = runTQ(t, "", "-i", ".", path, "-")
	if code != 2 || !strings.Contains(err, "standard input") {
		t.Fatalf("%d %s", code, err)
	}
}

func TestInPlaceLeavesFileOnErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.toml")
	src := []byte("# keep\nport = 8080\n")
	if err := os.WriteFile(path, src, 0644); err != nil {
		t.Fatal(err)
	}
	code, _, _ := runTQ(t, "", "-i", "***", path)
	if code != 3 {
		t.Fatal(code)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(src) {
		t.Fatalf("compile error changed file: %s", got)
	}
	code, _, _ = runTQ(t, "", "-i", `1+"a"`, path)
	if code != 5 {
		t.Fatal(code)
	}
	got, _ = os.ReadFile(path)
	if string(got) != string(src) {
		t.Fatalf("runtime error changed file: %s", got)
	}
	bad := filepath.Join(dir, "bad.toml")
	_ = os.WriteFile(bad, []byte("port = "), 0644)
	code, _, err := runTQ(t, "", "-i", ".", bad)
	if code != 5 || !strings.Contains(err, "parse error") {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-i", ".", filepath.Join(dir, "missing.toml"))
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestInPlaceNoOutputAndConversion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.toml")
	src := []byte("# keep\nport = 8080\n")
	_ = os.WriteFile(path, src, 0644)
	code, _, err := runTQ(t, "", "-i", "empty", path)
	if code != 0 || !strings.Contains(err, "left unchanged") {
		t.Fatalf("%d %s", code, err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(src) {
		t.Fatalf("empty output changed file: %s", got)
	}
	code, _, err = runTQ(t, "", "-i", "--yaml-output", ".", path)
	if code != 0 {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(path)
	if !strings.Contains(string(got), "port:") {
		t.Fatalf("conversion: %s", got)
	}
}

func TestRewriteFallbackAndParseErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.yaml")
	_ = os.WriteFile(path, []byte("# keep\n- 1\n- 2\n"), 0644)
	code, out, err := runTQ(t, "", "--yaml-output", ".[]", path)
	if code != 0 || !strings.Contains(out, "1") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, "=\n", "--toml-input", "--toml-output", ".")
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "--toml-output", ".", filepath.Join(dir, "missing.toml"))
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestParseInPlaceFlags(t *testing.T) {
	opt, err := parseArgs([]string{"-i", ".", "a.toml"})
	if err != nil || !opt.inPlace {
		t.Fatalf("%+v %v", opt, err)
	}
	opt, err = parseArgs([]string{"--in-place", "--toml-output", ".", "a.toml"})
	if err != nil || !opt.inPlace || !opt.outputFormatSet {
		t.Fatalf("%+v %v", opt, err)
	}
}
