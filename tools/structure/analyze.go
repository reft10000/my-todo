package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strconv"
)

const ginPath = "github.com/gin-gonic/gin"

var httpMethodOrder = map[string]int{"GET": 0, "POST": 1, "PUT": 2, "PATCH": 3, "DELETE": 4}

type result struct {
	endpoints  []endpoint
	impls      []implRow
	startup    []string
	goroutines []string
	externalIO []string
	reflects   []string
	unknowns   []string
}

type endpoint struct {
	method, path string
	handler      string
	usecases     []string
	capabilities []string
	dbOps        []string
}

type implRow struct {
	capability, impl, dbOps string
}

type route struct {
	method, path string
	handler      *types.Func
	handlerName  string
}

type wiring struct {
	ctor    *types.Func
	call    *ast.CallExpr
	info    *types.Info
	usecase *types.Named
}

type capability struct {
	iface *types.Named
	impl  types.Type
}

func (a *analyzer) analyze() result {
	routes := a.routes()

	fieldsByHandler := map[*types.Func][]*types.Var{}
	usedFields := map[*types.Var]bool{}
	for _, r := range routes {
		if r.handler == nil {
			continue
		}
		if _, done := fieldsByHandler[r.handler]; done {
			continue
		}
		fields := a.usecaseFields(r.handler)
		fieldsByHandler[r.handler] = fields
		for _, f := range fields {
			usedFields[f] = true
		}
	}
	wirings := a.wirings(usedFields)

	implRows := map[string]implRow{}
	var res result
	for _, r := range routes {
		ep := endpoint{method: r.method, path: r.path, handler: r.handlerName}
		for _, f := range fieldsByHandler[r.handler] {
			w, ok := wirings[f]
			if !ok {
				a.unknown(r.handlerName, "usecase のフィールド "+f.Name()+" に入る値が見つからない")
				ep.usecases = append(ep.usecases, "解析不能")
				continue
			}
			ep.usecases = append(ep.usecases, typeName(w.usecase))
			for _, c := range a.capabilities(w) {
				ep.capabilities = append(ep.capabilities, typeName(c.iface))
				for _, row := range a.implRows(c) {
					implRows[row.capability] = row
					ep.dbOps = append(ep.dbOps, row.dbOps)
				}
			}
		}
		res.endpoints = append(res.endpoints, ep)
	}
	sort.Slice(res.endpoints, func(i, j int) bool {
		ei, ej := res.endpoints[i], res.endpoints[j]
		if ei.path != ej.path {
			return ei.path < ej.path
		}
		return httpMethodOrder[ei.method] < httpMethodOrder[ej.method]
	})
	for _, row := range implRows {
		res.impls = append(res.impls, row)
	}
	sort.Slice(res.impls, func(i, j int) bool { return res.impls[i].capability < res.impls[j].capability })

	res.startup = a.startup()
	res.goroutines, res.externalIO, res.reflects = a.misc()
	for u := range a.unknowns {
		res.unknowns = append(res.unknowns, u)
	}
	sort.Strings(res.unknowns)
	return res
}

// routes は gin のルート登録（router.GET("/todos", h.List) など）を拾う
func (a *analyzer) routes() []route {
	var routes []route
	a.eachFunc(func(d funcDecl) {
		info := d.pkg.TypesInfo
		where := funcName(d.fn)
		ast.Inspect(d.decl.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if _, ok := httpMethodOrder[sel.Sel.Name]; !ok {
				return true
			}
			s := info.Selections[sel]
			if s == nil || s.Obj().Pkg() == nil || s.Obj().Pkg().Path() != ginPath {
				return true
			}
			method := sel.Sel.Name
			if len(call.Args) < 2 {
				a.unknown(where, method+" のルートに handler がない")
				return true
			}
			lit, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				a.unknown(where, method+" のルートのパスが文字列リテラルでない")
				return true
			}
			path, err := strconv.Unquote(lit.Value)
			if err != nil {
				a.unknown(where, method+" のルートのパスが読めない")
				return true
			}
			r := route{method: method, path: path}
			switch h := ast.Unparen(call.Args[len(call.Args)-1]).(type) {
			case *ast.FuncLit:
				r.handlerName = "(無名関数)"
			case *ast.SelectorExpr:
				hs := info.Selections[h]
				if hs == nil || hs.Kind() != types.MethodVal {
					a.unknown(where, method+" "+path+" の handler がメソッドでない")
					return true
				}
				r.handler = hs.Obj().(*types.Func)
				r.handlerName = funcName(r.handler)
			default:
				a.unknown(where, method+" "+path+" の handler がメソッドでない")
				return true
			}
			routes = append(routes, r)
			return true
		})
	})
	return routes
}

// usecaseFields は handler の中の h.usecases.<フィールド>.Execute(...) を拾い、そのフィールドを返す
func (a *analyzer) usecaseFields(handler *types.Func) []*types.Var {
	d, ok := a.decls[handler]
	if !ok {
		a.unknown(funcName(handler), "handler の定義が見つからない")
		return nil
	}
	info := d.pkg.TypesInfo
	var recv types.Object
	if d.decl.Recv != nil && len(d.decl.Recv.List) > 0 && len(d.decl.Recv.List[0].Names) > 0 {
		recv = info.Defs[d.decl.Recv.List[0].Names[0]]
	}
	var fields []*types.Var
	ast.Inspect(d.decl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sel.Sel.Name != "Execute" {
			// h.usecases.Get.Validate(...) のような、レシーバーから2段のフィールドを辿った先のメソッドは
			// usecase の呼び出しとみなす。黙って落とすと、Execute 以外で usecase を呼んでも出力に現れないため
			inner, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			outer, ok := ast.Unparen(inner.X).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := ast.Unparen(outer.X).(*ast.Ident); ok && recv != nil && info.Uses[id] == recv {
				a.unknown(funcName(handler), "usecase の Execute 以外のメソッド "+sel.Sel.Name+" の呼び出し")
			}
			return true
		}
		if inner, ok := ast.Unparen(sel.X).(*ast.SelectorExpr); ok {
			if s := info.Selections[inner]; s != nil && s.Kind() == types.FieldVal {
				fields = append(fields, s.Obj().(*types.Var))
				return true
			}
		}
		a.unknown(funcName(handler), "usecase のフィールドを辿れない Execute の呼び出し")
		return true
	})
	return fields
}

// wirings は main.go などの構造体リテラル（handler.TodoUsecases{Create: usecase.NewCreateTodo(repo)}）から、
// handler が使うフィールドに入る usecase のコンストラクタを拾う
func (a *analyzer) wirings(fields map[*types.Var]bool) map[*types.Var]wiring {
	res := map[*types.Var]wiring{}
	a.eachFunc(func(d funcDecl) {
		info := d.pkg.TypesInfo
		ast.Inspect(d.decl.Body, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, elt := range cl.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				field, ok := info.Uses[key].(*types.Var)
				if !ok || !fields[field] {
					continue
				}
				call, ok := ast.Unparen(kv.Value).(*ast.CallExpr)
				var ctor *types.Func
				if ok {
					ctor = calleeFunc(info, call)
				}
				if ctor == nil {
					a.unknown(funcName(d.fn), field.Name()+" に入る値がコンストラクタの呼び出しでない")
					continue
				}
				results := ctor.Type().(*types.Signature).Results()
				var uc *types.Named
				if results.Len() > 0 {
					uc = namedOf(results.At(0).Type())
				}
				if uc == nil {
					a.unknown(funcName(d.fn), funcName(ctor)+" の戻り値が usecase の型でない")
					continue
				}
				res[field] = wiring{ctor: ctor, call: call, info: info, usecase: uc}
			}
			return true
		})
	})
	return res
}

// capabilities は usecase の構造体のうち domain の interface 型のフィールドを能力とし、
// その実装をコンストラクタに渡した引数の型から決める
func (a *analyzer) capabilities(w wiring) []capability {
	st, ok := w.usecase.Underlying().(*types.Struct)
	if !ok {
		a.unknown(typeName(w.usecase), "usecase が構造体でない")
		return nil
	}
	params := w.ctor.Type().(*types.Signature).Params()
	var caps []capability
	for i := 0; i < st.NumFields(); i++ {
		iface, ok := st.Field(i).Type().(*types.Named)
		if !ok || !types.IsInterface(iface) || !a.isScopePkg(iface.Obj().Pkg()) || iface.Obj().Pkg().Name() != "domain" {
			continue
		}
		c := capability{iface: iface}
		idx, count := -1, 0
		for j := 0; j < params.Len(); j++ {
			if types.Identical(params.At(j).Type(), iface) {
				idx, count = j, count+1
			}
		}
		switch {
		case count != 1 || idx >= len(w.call.Args):
			a.unknown(typeName(w.usecase), typeName(iface)+" の実装をコンストラクタの引数から辿れない")
		case types.IsInterface(w.info.TypeOf(w.call.Args[idx])):
			a.unknown(typeName(w.usecase), typeName(iface)+" に渡す値が具体的な型でない")
		default:
			c.impl = w.info.TypeOf(w.call.Args[idx])
		}
		caps = append(caps, c)
	}
	return caps
}

func (a *analyzer) implRows(c capability) []implRow {
	iface := c.iface.Underlying().(*types.Interface)
	var rows []implRow
	for i := 0; i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		row := implRow{capability: typeName(c.iface) + "." + m.Name(), impl: "解析不能", dbOps: "解析不能"}
		if c.impl != nil {
			obj, _, _ := types.LookupFieldOrMethod(c.impl, true, m.Pkg(), m.Name())
			if f, ok := obj.(*types.Func); ok {
				row.impl = funcName(f)
				row.dbOps = renderOps(a.dbOps(f))
			}
		}
		rows = append(rows, row)
	}
	return rows
}
