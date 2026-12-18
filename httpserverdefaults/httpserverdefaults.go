// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

// Package httpserverdefaults defines an Analyzer that checks net/http.Server literals
// for the standard defensive timeout and header size settings.
package httpserverdefaults

import (
	"errors"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/cilium/linters/analysisutil"
)

// Analyzer checks that net/http.Server composite literals explicitly set
// request timeouts and a maximum header size.
var Analyzer = &analysis.Analyzer{
	Name:     "httpserverdefaults",
	Doc:      "check that http.Server literals set timeouts and MaxHeaderBytes",
	URL:      "https://github.com/cilium/linters",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	if !analysisutil.ImportsPackage(pass.Pkg, "net/http") {
		return nil, nil // doesn't directly import io package
	}

	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, errors.New("require analyzer of type *inspector.Inspector")
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(node ast.Node) {
		lit := node.(*ast.CompositeLit)
		if !isHTTPServer(pass.TypesInfo.TypeOf(lit)) {
			return
		}

		set := make(map[string]ast.Expr, len(lit.Elts))
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				// Positional literals initialize every field and are rejected by
				// the Go compiler for this type because it contains unexported fields.
				return
			}
			key, ok := kv.Key.(*ast.Ident)
			if ok {
				set[key.Name] = kv.Value
			}
		}

		var missing []string
		for _, field := range []string{
			"ReadHeaderTimeout",
			"WriteTimeout",
			"IdleTimeout",
			"MaxHeaderBytes",
		} {
			value, exists := set[field]
			if !exists || isZeroConstant(pass.TypesInfo, value) {
				missing = append(missing, field)
			}
		}
		if len(missing) != 0 {
			s := ""
			if len(missing) > 1 {
				s = "s"
			}
			pass.Reportf(lit.Pos(), "http.Server literal is missing or has zero value%s for required field%s: %s", s, s, strings.Join(missing, ", "))
		}
	})
	return nil, nil
}

func isZeroConstant(info *types.Info, expr ast.Expr) bool {
	value := info.Types[expr].Value
	return value != nil && (value.Kind() == constant.Int || value.Kind() == constant.Float) && constant.Sign(value) == 0
}

func isHTTPServer(typ types.Type) bool {
	if typ == nil {
		return false
	}
	typ = types.Unalias(typ)
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(ptr.Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok || named.Obj().Name() != "Server" || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == "net/http"
}
