// Package gocron teaches routeflow gocron v2 jobs (github.com/go-co-op/gocron/v2).
package gocron

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"time"

	"routeflow/internal/load"
	"routeflow/internal/rules"
)

const pkg = "github.com/go-co-op/gocron/v2"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Jobs:     []rules.Job{{Pkg: pkg, Recv: "Scheduler", Name: "NewJob", Router: "gocron", Def: 0, Task: 1, Wrap: "NewTask"}},
	Schedule: schedule,
}

// schedule describes a gocron job definition: CronJob, DurationJob, OneTimeJob, DailyJob...
func schedule(a rules.Analyzer, p *load.Package, fn *types.Func, call *ast.CallExpr) string {
	if fn.Pkg().Path() != pkg {
		return ""
	}
	var a0 ast.Expr
	if len(call.Args) > 0 {
		a0 = call.Args[0]
	}
	switch fn.Name() {
	case "CronJob":
		if s := a.Strings(p, a0); len(s) > 0 {
			return "cron " + s[0]
		}
		return "cron " + types.ExprString(a0)
	case "DurationJob", "DurationRandomJob":
		if tv, ok := p.Info.Types[a0]; ok && tv.Value != nil {
			if v, ok := constant.Int64Val(tv.Value); ok {
				return "every " + time.Duration(v).String()
			}
		}
		return "every " + types.ExprString(a0)
	case "OneTimeJob":
		return "once"
	case "DailyJob", "WeeklyJob", "MonthlyJob":
		return strings.TrimSuffix(strings.ToLower(fn.Name()), "job")
	}
	return ""
}
