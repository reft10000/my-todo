package main

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

type op struct {
	table, kind string
	inTx        bool
}

type opState struct {
	ops     []op
	inTx    bool
	visited map[*types.Func]bool
}

var entBuilderSuffixes = []string{"CreateBulk", "UpdateOne", "DeleteOne", "Client", "Query", "Create", "Update", "Delete"}

var (
	clientBuilders = set("Query", "Create", "CreateBulk", "MapCreateBulk", "Update", "UpdateOne", "UpdateOneID", "Delete", "DeleteOne", "DeleteOneID")
	queryModifiers = set("Where", "Order", "Limit", "Offset", "Unique", "Select", "ForUpdate", "ForShare", "Clone", "Modify")
	queryList      = set("All", "AllX", "IDs", "IDsX")
	querySingle    = set("Only", "OnlyX", "First", "FirstX", "OnlyID", "OnlyIDX", "FirstID", "FirstIDX", "Exist", "ExistX")
	queryCount     = set("Count", "CountX")
	writeTerminals = set("Save", "SaveX", "Exec", "ExecX")
)

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

func (a *analyzer) dbOps(f *types.Func) []op {
	st := &opState{visited: map[*types.Func]bool{}}
	a.collectOps(f, st)
	return st.ops
}

// collectOps は関数の中の ent の呼び出しをソースの順に分類する。
// アプリの中の関数を静的に呼んでいれば、その中も辿る
func (a *analyzer) collectOps(f *types.Func, st *opState) {
	if st.visited[f] {
		return
	}
	st.visited[f] = true
	d, ok := a.decls[f]
	if !ok {
		return
	}
	info := d.pkg.TypesInfo
	sig := f.Type().(*types.Signature)
	where := funcName(f)
	ast.Inspect(d.decl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if _, ok := call.Fun.(*ast.FuncLit); ok {
			return true
		}
		callee := calleeFunc(info, call)
		if callee == nil {
			if !isConversionOrBuiltin(info, call) && !isParamCall(info, call, sig) {
				a.unknown(where, "静的に辿れない関数の呼び出し")
			}
			return true
		}
		if callee.Pkg() != nil && a.isEntPkg(callee.Pkg().Path()) {
			a.classifyEnt(call, callee, st, where)
			return true
		}
		if isInterfaceMethod(callee) {
			if a.isScopePkg(callee.Pkg()) {
				a.unknown(where, "interface 越しの呼び出し "+funcName(callee))
			}
			return true
		}
		a.collectOps(callee, st)
		return true
	})
}

func (a *analyzer) classifyEnt(call *ast.CallExpr, callee *types.Func, st *opState, where string) {
	m := callee.Name()
	recv := callee.Type().(*types.Signature).Recv()
	if recv == nil {
		if m == "Open" {
			st.ops = append(st.ops, op{kind: "DB接続 (ent.Open)", inTx: st.inTx})
		}
		return
	}
	n := namedOf(recv.Type())
	if n == nil {
		a.unknown(where, "分類できない ent の呼び出し "+m)
		return
	}
	recvName := n.Obj().Name()
	switch {
	case recvName == "Tx":
		switch m {
		case "Commit":
			st.inTx = false
		case "Rollback":
		default:
			a.unknown(where, "分類できない ent の呼び出し Tx."+m)
		}
		return
	case recvName == "Client":
		switch m {
		case "Tx", "BeginTx":
			st.inTx = true
		case "Close":
		default:
			a.unknown(where, "分類できない ent の呼び出し Client."+m)
		}
		return
	case recvName == "Schema" && m == "Create":
		st.ops = append(st.ops, op{kind: "DDL (Schema.Create)", inTx: st.inTx})
		return
	}

	entity, kind := splitEntType(recvName)
	var opKind string
	switch kind {
	case "Client":
		switch {
		case clientBuilders[m]:
			return
		case m == "Get" || m == "GetX":
			opKind = "SELECT"
		}
	case "Query":
		chain := chainMethods(call)
		switch {
		case queryModifiers[m] || strings.HasPrefix(m, "With"):
			return
		case chain["ForUpdate"] && (queryList[m] || querySingle[m]):
			opKind = "SELECT FOR UPDATE"
		case queryList[m] && chain["Limit"]:
			opKind = "SELECT (LIMITあり)"
		case queryList[m]:
			opKind = "SELECT (LIMITなし)"
		case querySingle[m]:
			opKind = "SELECT"
		case queryCount[m]:
			opKind = "COUNT"
		}
	case "Create", "CreateBulk":
		switch {
		case isSetter(m):
			return
		case writeTerminals[m]:
			opKind = "INSERT"
		}
	case "UpdateOne", "Update":
		switch {
		case isSetter(m) || m == "Where" || m == "Select":
			return
		case writeTerminals[m]:
			opKind = "UPDATE"
		}
	case "DeleteOne", "Delete":
		switch {
		case m == "Where":
			return
		case writeTerminals[m]:
			opKind = "DELETE"
		}
	}
	if opKind == "" {
		a.unknown(where, "分類できない ent の呼び出し "+recvName+"."+m)
		return
	}
	st.ops = append(st.ops, op{table: a.table(entity, where), kind: opKind, inTx: st.inTx})
}

func splitEntType(name string) (entity, kind string) {
	for _, s := range entBuilderSuffixes {
		if strings.HasSuffix(name, s) && len(name) > len(s) {
			return strings.TrimSuffix(name, s), s
		}
	}
	return name, ""
}

// chainMethods は todo.Query().Where(...).Limit(n).All(ctx) のような呼び出しの連なりから、メソッド名を集める
func chainMethods(call *ast.CallExpr) map[string]bool {
	names := map[string]bool{}
	x := ast.Expr(call)
	for {
		c, ok := ast.Unparen(x).(*ast.CallExpr)
		if !ok {
			return names
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			return names
		}
		names[sel.Sel.Name] = true
		x = sel.X
	}
}

func isSetter(m string) bool {
	for _, p := range []string{"Set", "Clear", "Add", "Append", "Remove"} {
		if strings.HasPrefix(m, p) {
			return true
		}
	}
	return false
}

// table は ent の生成コードの <entity>.Table 定数からテーブル名を取る
func (a *analyzer) table(entity, where string) string {
	if p, ok := a.pkgs[a.entRoot+"/"+strings.ToLower(entity)]; ok {
		if c, ok := p.Types.Scope().Lookup("Table").(*types.Const); ok && c.Val().Kind() == constant.String {
			return constant.StringVal(c.Val())
		}
	}
	a.unknown(where, entity+" のテーブル名が見つからない")
	return strings.ToLower(entity)
}

func (a *analyzer) isScopePkg(p *types.Package) bool {
	if p == nil {
		return false
	}
	for _, s := range a.scope {
		if s.PkgPath == p.Path() {
			return true
		}
	}
	return false
}

func isInterfaceMethod(f *types.Func) bool {
	recv := f.Type().(*types.Signature).Recv()
	return recv != nil && types.IsInterface(recv.Type())
}

func isConversionOrBuiltin(info *types.Info, call *ast.CallExpr) bool {
	tv, ok := info.Types[call.Fun]
	return ok && (tv.IsType() || tv.IsBuiltin())
}

// isParamCall は、引数で受け取った関数（更新の fn などのコールバック）の呼び出しかを判定する
func isParamCall(info *types.Info, call *ast.CallExpr, sig *types.Signature) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok {
		return false
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if sig.Params().At(i) == v {
			return true
		}
	}
	return false
}

func renderOps(ops []op) string {
	if len(ops) == 0 {
		return "なし"
	}
	tables := map[string]bool{}
	for _, o := range ops {
		if o.table != "" {
			tables[o.table] = true
		}
	}
	single := len(tables) == 1
	label := func(o op) string {
		if single || o.table == "" {
			return o.kind
		}
		return o.table + " " + o.kind
	}
	var parts, tx []string
	flush := func() {
		if len(tx) > 0 {
			parts = append(parts, "TX { "+strings.Join(tx, ", ")+" }")
			tx = nil
		}
	}
	for _, o := range ops {
		if o.inTx {
			tx = append(tx, label(o))
			continue
		}
		flush()
		parts = append(parts, label(o))
	}
	flush()
	s := strings.Join(parts, ", ")
	if single {
		for t := range tables {
			return t + ": " + s
		}
	}
	return s
}
