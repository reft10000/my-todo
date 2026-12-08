package main

import (
	"errors"
	"go/ast"
	"go/types"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type analyzer struct {
	root     string
	pkgs     map[string]*packages.Package
	scope    []*packages.Package
	entRoot  string
	decls    map[*types.Func]funcDecl
	unknowns map[string]bool
}

type funcDecl struct {
	decl *ast.FuncDecl
	pkg  *packages.Package
	fn   *types.Func
}

func load(root string, overlay map[string][]byte) (*analyzer, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
		Dir:     absRoot,
		Overlay: overlay,
	}
	// 解析の範囲を、アプリの入口（cmd）から辿れるパッケージに限る
	loaded, err := packages.Load(cfg, "./cmd/...")
	if err != nil {
		return nil, err
	}
	if packages.PrintErrors(loaded) > 0 {
		return nil, errors.New("パッケージの読み込みに失敗しました")
	}

	a := &analyzer{
		root:     absRoot,
		pkgs:     map[string]*packages.Package{},
		decls:    map[*types.Func]funcDecl{},
		unknowns: map[string]bool{},
	}
	packages.Visit(loaded, nil, func(p *packages.Package) { a.pkgs[p.PkgPath] = p })

	for path, p := range a.pkgs {
		if a.underRoot(p) && p.Name == "ent" && p.Imports["entgo.io/ent"] != nil {
			a.entRoot = path
		}
	}
	for _, p := range a.pkgs {
		if a.underRoot(p) && !a.isEntPkg(p.PkgPath) {
			a.scope = append(a.scope, p)
		}
	}
	sort.Slice(a.scope, func(i, j int) bool { return a.scope[i].PkgPath < a.scope[j].PkgPath })

	a.eachFunc(func(d funcDecl) { a.decls[d.fn] = d })
	return a, nil
}

func (a *analyzer) underRoot(p *packages.Package) bool {
	return len(p.GoFiles) > 0 && strings.HasPrefix(p.GoFiles[0], a.root+string(filepath.Separator))
}

func (a *analyzer) isEntPkg(path string) bool {
	return a.entRoot != "" && (path == a.entRoot || strings.HasPrefix(path, a.entRoot+"/"))
}

func (a *analyzer) relDir(p *packages.Package) string {
	rel, err := filepath.Rel(a.root, filepath.Dir(p.GoFiles[0]))
	if err != nil {
		return p.PkgPath
	}
	return filepath.ToSlash(rel)
}

func (a *analyzer) eachFunc(f func(d funcDecl)) {
	for _, p := range a.scope {
		for _, file := range p.Syntax {
			for _, decl := range file.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				fn, ok := p.TypesInfo.Defs[fd.Name].(*types.Func)
				if !ok {
					continue
				}
				f(funcDecl{decl: fd, pkg: p, fn: fn})
			}
		}
	}
}

func (a *analyzer) unknown(where, msg string) {
	a.unknowns[where+": "+msg] = true
}

func funcName(f *types.Func) string {
	if recv := f.Type().(*types.Signature).Recv(); recv != nil {
		if n := namedOf(recv.Type()); n != nil {
			return f.Pkg().Name() + "." + n.Obj().Name() + "." + f.Name()
		}
	}
	return f.Pkg().Name() + "." + f.Name()
}

func typeName(n *types.Named) string {
	return n.Obj().Pkg().Name() + "." + n.Obj().Name()
}

func namedOf(t types.Type) *types.Named {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, _ := t.(*types.Named)
	return n
}

func calleeFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	var obj types.Object
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = info.Uses[fun]
	case *ast.SelectorExpr:
		if sel := info.Selections[fun]; sel != nil {
			obj = sel.Obj()
		} else {
			obj = info.Uses[fun.Sel]
		}
	}
	f, _ := obj.(*types.Func)
	return f
}
