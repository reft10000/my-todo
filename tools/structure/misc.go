package main

import (
	"go/ast"
	"go/types"
	"sort"
)

var (
	httpClientFuncs = set("Get", "Post", "PostForm", "Head", "NewRequest", "NewRequestWithContext")
	osFileFuncs     = set("Open", "OpenFile", "Create", "ReadFile", "WriteFile", "Remove", "RemoveAll", "Mkdir", "MkdirAll", "Rename")
)

// startup は main から静的に辿れる DB 操作（接続・DDL など）を拾う
func (a *analyzer) startup() []string {
	var lines []string
	for _, d := range a.decls {
		if d.pkg.Name != "main" || d.fn.Name() != "main" || d.decl.Recv != nil {
			continue
		}
		lines = append(lines, funcName(d.fn)+": "+renderOps(a.dbOps(d.fn)))
	}
	sort.Strings(lines)
	return lines
}

// misc は goroutine の起動・DB 以外の外部I/O・reflect の使用を拾う
func (a *analyzer) misc() (goroutines, externalIO, reflects []string) {
	gos, ios := map[string]bool{}, map[string]bool{}
	a.eachFunc(func(d funcDecl) {
		where := funcName(d.fn)
		ast.Inspect(d.decl.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GoStmt:
				gos[where] = true
			case *ast.CallExpr:
				f := calleeFunc(d.pkg.TypesInfo, n)
				if f == nil || f.Pkg() == nil {
					return true
				}
				if desc := externalIOCall(f); desc != "" {
					ios[where+": "+desc] = true
				}
			}
			return true
		})
	})
	for _, p := range a.scope {
		if p.Imports["reflect"] != nil {
			reflects = append(reflects, a.relDir(p))
		}
	}
	return sortedKeys(gos), sortedKeys(ios), reflects
}

func externalIOCall(f *types.Func) string {
	recv := f.Type().(*types.Signature).Recv()
	switch f.Pkg().Path() {
	case "net/http":
		if recv == nil && httpClientFuncs[f.Name()] {
			return "net/http." + f.Name()
		}
		if recv != nil {
			if n := namedOf(recv.Type()); n != nil && n.Obj().Name() == "Client" {
				return "net/http.Client." + f.Name()
			}
		}
	case "os":
		if recv == nil && osFileFuncs[f.Name()] {
			return "os." + f.Name()
		}
	case "os/exec", "net":
		return f.Pkg().Path() + "." + f.Name()
	case "database/sql":
		if recv == nil && f.Name() == "Open" {
			return "database/sql.Open"
		}
	}
	return ""
}

func sortedKeys(m map[string]bool) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
