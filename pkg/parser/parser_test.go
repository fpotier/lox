package parser_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
	"github.com/fpotier/lox/pkg/parser"
)

var update = flag.Bool("update", false, "update parser snapshot files")

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "EOF",
			input: "",
		},
		{
			name: "Variable declaration",
			input: `
			var a;
			var b = false;
			`,
		},
		{
			name: "Function declaration",
			input: `
			fun a() {}
			fun b(c) {}
			`,
		},
		{
			name: "Class declaration",
			input: `
			class ParentClass {}
			class ChildClass < ParentClass {}
			class ClassWithMethod {
				a() {}
			}
			`,
		},
		{
			name: "Block statement",
			input: `
			{}
			{
				var a;
			}
			`,
		},
		{
			name: "For loops",
			input: `
			`,
		},
		{
			name:  "Print statement",
			input: "print 5;",
		},
		{
			name:  "Return statement",
			input: "fun a() { return; }",
		},
		{
			name: "If statement",
			input: `
			if (true)
			    print true;
			`,
		},
		{
			name: "While loops",
			input: `
			`,
		},
		{
			name: "Literal",
			input: `
			false;
			true;
			nil;
			`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errReporter := loxerror.NewJSONErrorFormatter()
			p := parser.NewParser(errReporter, lexer.NewLexer(errReporter, tc.input).Tokens())
			statements := p.Parse()

			var builder strings.Builder
			printer := ast.NewAstPrinter(&builder, 2)
			printer.Dump(statements)
			actual := builder.String()

			filename := filepath.Join(
				"testdata",
				strings.ToLower(strings.ReplaceAll(tc.name, " ", "_")),
			)

			if *update {
				if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
					t.Fatalf("create testdata dir: %v", err)
				}
				if err := os.WriteFile(filename, []byte(actual), 0o644); err != nil {
					t.Fatalf("write snapshot file %s: %v", filename, err)
				}
				return
			}

			expectedBytes, err := os.ReadFile(filename)
			if err != nil {
				t.Fatalf(
					"read snapshot file %s (run with -update to create): %v",
					filename,
					err,
				)
			}

			expected := string(expectedBytes)
			if actual != expected {
				t.Errorf("snapshot mismatch for %q (%s)\n--- expected ---\n%s\n--- actual ---\n%s",
					tc.name, filename, expected, actual)
			}
		})
	}
}
