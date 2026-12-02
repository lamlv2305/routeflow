package classify

import (
	"regexp"
	"strings"
)

var (
	sqlcName  = regexp.MustCompile(`(?m)^\s*--\s*name:\s*(\w+)`)
	sqlTables = regexp.MustCompile(`(?i)\b(?:FROM|JOIN|INTO|UPDATE)\s+("?[\w.]+"?)`)
	sqlVerbs  = map[string]bool{"SELECT": true, "INSERT": true, "UPDATE": true, "DELETE": true, "WITH": true, "MERGE": true, "UPSERT": true, "REPLACE": true}
	sqlMain   = regexp.MustCompile(`(?i)\)\s*(SELECT|INSERT|UPDATE|DELETE|MERGE)\b`)
	sqlCTE    = regexp.MustCompile(`(?i)\b(\w+)\s+AS\s*\(`)
)

// SQLSummary turns a query into "VERB tables", or "Name (VERB tables)" for sqlc queries.
func SQLSummary(q string) (string, bool) {
	body := stripComments(q)
	fields := strings.Fields(body)
	if len(fields) == 0 {
		return "", false
	}
	verb := strings.ToUpper(fields[0])
	if !sqlVerbs[verb] {
		return "", false
	}
	ctes := map[string]bool{}
	if verb == "WITH" {
		for _, m := range sqlCTE.FindAllStringSubmatch(body, -1) {
			ctes[strings.ToLower(m[1])] = true
		}
		verb = "SELECT"
		if ms := sqlMain.FindAllStringSubmatch(body, -1); len(ms) > 0 {
			verb = strings.ToUpper(ms[len(ms)-1][1])
		}
	}
	var tables []string
	seen := map[string]bool{}
	for _, m := range sqlTables.FindAllStringSubmatch(body, -1) {
		t := strings.ReplaceAll(m[1], `"`, "")
		lt := strings.ToLower(t)
		if seen[lt] || ctes[lt] || lt == "set" {
			continue
		}
		seen[lt] = true
		tables = append(tables, t)
	}
	sum := strings.TrimSpace(verb + " " + strings.Join(tables, ", "))
	if m := sqlcName.FindStringSubmatch(q); m != nil {
		sum = m[1] + " (" + sum + ")"
	}
	return sum, true
}

func stripComments(q string) string {
	var lines []string
	for l := range strings.SplitSeq(q, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "--") {
			continue
		}
		lines = append(lines, l)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
