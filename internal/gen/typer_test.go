package gen

// typer_test.go pins the table-name binding of the generated Typer: when the
// model declares a TableName() method (returning either a string literal or a
// string constant declared in the same file), the generated var carries that
// table name; when the name cannot be resolved, the binding trio is still
// generated with tableName left empty (InjectTable becomes a no-op and
// WithTable("") renders unqualified columns).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTyperSample writes a self-contained model sample file and returns its
// path (the generator requires the input file to live inside a Go module).
func writeTyperSample(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module temp.test\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	path := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}
	return path
}

// genTyperOutput runs the generator and returns the generated file content.
func genTyperOutput(t *testing.T, path string) string {
	t.Helper()
	outputDir := filepath.Join(filepath.Dir(path), "out")
	g := &Generator{Files: map[string]*File{}, outPath: outputDir}
	if err := g.Process(path); err != nil {
		t.Fatalf("Process error: %v", err)
	}
	if err := g.Gen(); err != nil {
		t.Fatalf("Gen error: %v", err)
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("read output dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("no files generated in %s", outputDir)
	}
	out, err := os.ReadFile(filepath.Join(outputDir, entries[0].Name()))
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}
	return string(out)
}

func TestTyperTableNameBinding(t *testing.T) {
	t.Run("constant reference resolves into the table name", func(t *testing.T) {
		src := `package sample

const TableNamePet = "pets"

type Pet struct {
	ID   uint   ` + "`gorm:\"column:id\"`" + `
	Name string ` + "`gorm:\"column:name\"`" + `
}

func (Pet) TableName() string { return TableNamePet }
`
		out := genTyperOutput(t, writeTyperSample(t, src))
		for _, want := range []string{
			"tableName string",
			"func (t PetTyper) TableName() string {",
			"func (t PetTyper) InjectTable() PetTyper {",
			"t.ID.WithTable(t.tableName)",
			"t.Name.WithTable(t.tableName)",
			`tableName: "pets"`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("generated output missing %q\noutput:\n%s", want, out)
			}
		}
	})

	t.Run("string literal return and pointer receiver also resolve", func(t *testing.T) {
		src := `package sample

type Pet struct {
	ID uint ` + "`gorm:\"column:id\"`" + `
}

func (*Pet) TableName() string { return "pets" }
`
		out := genTyperOutput(t, writeTyperSample(t, src))
		for _, want := range []string{
			"tableName string",
			"func (t PetTyper) InjectTable() PetTyper {",
			`tableName: "pets"`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("generated output missing %q\noutput:\n%s", want, out)
			}
		}
	})

	t.Run("no TableName method leaves tableName empty but still generates the trio", func(t *testing.T) {
		src := `package sample

type Pet struct {
	ID uint ` + "`gorm:\"column:id\"`" + `
}
`
		out := genTyperOutput(t, writeTyperSample(t, src))
		for _, want := range []string{
			"tableName string",
			"func (t PetTyper) TableName() string {",
			"func (t PetTyper) InjectTable() PetTyper {",
			`tableName: ""`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("generated output missing %q\noutput:\n%s", want, out)
			}
		}
	})

	t.Run("cross-package constants and dynamic expressions leave tableName empty", func(t *testing.T) {
		for name, src := range map[string]string{
			"cross-package constant": `package sample

import "temp.test/other"

type Pet struct {
	ID uint ` + "`gorm:\"column:id\"`" + `
}

func (Pet) TableName() string { return other.TableNamePet }
`,
			"dynamic expression": `package sample

import "fmt"

type Pet struct {
	ID uint ` + "`gorm:\"column:id\"`" + `
}

func (Pet) TableName() string { return fmt.Sprintf("pets_%s", "2026") }
`,
		} {
			t.Run(name, func(t *testing.T) {
				out := genTyperOutput(t, writeTyperSample(t, src))
				// Unresolvable names do not omit the trio; they only leave
				// tableName empty (an empty name makes InjectTable a no-op,
				// WithTable("") renders unqualified columns).
				for _, want := range []string{"tableName string", "InjectTable", "WithTable", `tableName: ""`} {
					if !strings.Contains(out, want) {
						t.Errorf("generated output missing %q\noutput:\n%s", want, out)
					}
				}
			})
		}
	})

	t.Run("WithTable renames and InjectTable binds columns to the new name", func(t *testing.T) {
		src := `package sample

const TableNamePet = "pets"

type Pet struct {
	ID uint ` + "`gorm:\"column:id\"`" + `
}

func (Pet) TableName() string { return TableNamePet }
`
		out := genTyperOutput(t, writeTyperSample(t, src))
		for _, want := range []string{
			"func (t PetTyper) WithTable(tableName string) PetTyper {",
			"tableName: tableName,",
			"t.ID.WithTable(tableName)",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("generated output missing %q\noutput:\n%s", want, out)
			}
		}
	})
}
