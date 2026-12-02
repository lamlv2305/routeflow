package model

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	paramRe = regexp.MustCompile(`[:*]([A-Za-z0-9_]+)|\{([A-Za-z0-9_]+)(\.\.\.)?\}`)
	nonWord = regexp.MustCompile(`[^a-z0-9]+`)
	verRe   = regexp.MustCompile(`^v[0-9]+$`)
)

// Slug turns "PUT /api/v1/users/:id" into "put-api-v1-users-id".
func Slug(method, path string) string {
	s := paramRe.ReplaceAllString(method+" "+path, "$1$2")
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// AssignIDs sorts endpoints by (Path, Method) and gives each a unique slug ID.
func AssignIDs(eps []Endpoint) {
	sort.SliceStable(eps, func(i, j int) bool {
		if eps[i].Path != eps[j].Path {
			return eps[i].Path < eps[j].Path
		}
		return eps[i].Method < eps[j].Method
	})
	used := map[string]int{}
	for i := range eps {
		id := Slug(eps[i].Method, eps[i].Path)
		if id == "" {
			id = "endpoint"
		}
		used[id]++
		if n := used[id]; n > 1 {
			id = fmt.Sprintf("%s-%d", id, n)
		}
		eps[i].ID = id
	}
}

// CRUD maps an HTTP method and path to a CRUD op and resource (spec §4.5).
func CRUD(method, path string) (op, resource string) {
	switch strings.ToUpper(method) {
	case "POST":
		op = "Create"
	case "GET":
		op = "Read"
	case "PUT", "PATCH":
		op = "Update"
	case "DELETE":
		op = "Delete"
	}
	return op, Resource(path)
}

// Resource is the first path segment after skipping "api", version segments and params.
func Resource(path string) string {
	for seg := range strings.SplitSeq(path, "/") {
		if seg == "" || seg == "api" || verRe.MatchString(seg) || strings.HasPrefix(seg, ":") ||
			strings.HasPrefix(seg, "*") || strings.HasPrefix(seg, "{") {
			continue
		}
		return seg
	}
	return ""
}

// Topics indexes publishers and consumers by topic, sorted by name.
func Topics(eps []Endpoint) []Topic {
	by := map[string]*Topic{}
	get := func(name string) *Topic {
		if by[name] == nil {
			by[name] = &Topic{Name: name, Publishers: []string{}, Consumers: []string{}}
		}
		return by[name]
	}
	for _, ep := range eps {
		for _, t := range ep.Publishes {
			get(t).Publishers = append(get(t).Publishers, ep.ID)
		}
		if ep.Kind == "consumer" {
			for _, t := range ep.Topics {
				get(t).Consumers = append(get(t).Consumers, ep.ID)
			}
		}
	}
	out := make([]Topic, 0, len(by))
	for _, t := range by {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
