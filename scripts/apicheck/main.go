// Command apicheck emits the exported API surface of the root fusion package
// as JSON, so the docs site can verify its reference pages against the real
// code. Run from the repository root:
//
//	go run ./scripts/apicheck
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

// Surface describes the exported API the documentation must account for.
type Surface struct {
	Methods      []string `json:"methods"`      // exported methods on *DB
	Funcs        []string `json:"funcs"`        // exported package-level funcs
	ConfigFields []string `json:"configFields"` // exported Config fields
	Sentinels    []string `json:"sentinels"`    // exported Err* vars
}

func main() {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "apicheck: %v\n", err)
		os.Exit(1)
	}
	pkg, ok := pkgs["fusion"]
	if !ok {
		fmt.Fprintln(os.Stderr, `apicheck: no "fusion" package in current directory (run from the repo root)`)
		os.Exit(1)
	}

	var s Surface
	seen := map[string]bool{}
	add := func(list *[]string, name string) {
		if !seen[name] {
			seen[name] = true
			*list = append(*list, name)
		}
	}

	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil { // package-level function
					if d.Name.IsExported() {
						add(&s.Funcs, d.Name.Name)
					}
					continue
				}
				// Method: match receiver *DB (value or pointer form).
				star, ok := d.Recv.List[0].Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				if ident, ok := star.X.(*ast.Ident); ok && ident.Name == "DB" && d.Name.IsExported() {
					add(&s.Methods, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						if sp.Name.Name == "Config" {
							if st, ok := sp.Type.(*ast.StructType); ok {
								for _, f := range st.Fields.List {
									for _, name := range f.Names {
										if name.IsExported() {
											add(&s.ConfigFields, name.Name)
										}
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, name := range sp.Names {
							if name.IsExported() && len(name.Name) > 3 && name.Name[:3] == "Err" {
								add(&s.Sentinels, name.Name)
							}
						}
					}
				}
			}
		}
	}

	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "apicheck: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
