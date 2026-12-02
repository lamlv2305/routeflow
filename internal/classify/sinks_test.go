package classify

import (
	"go/types"
	"testing"

	"routeflow/internal/plugins"
)

func fakeFunc(pkgPath, recv, name string) *types.Func {
	pkg := types.NewPackage(pkgPath, "p")
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	if recv != "" {
		tn := types.NewTypeName(0, pkg, recv, nil)
		named := types.NewNamed(tn, types.NewStruct(nil, nil), nil)
		sig = types.NewSignatureType(types.NewVar(0, pkg, "r", types.NewPointer(named)), nil, nil, nil, nil, false)
	}
	return types.NewFunc(0, pkg, name, sig)
}

func TestMatchRedisDel(t *testing.T) {
	s, ok := MatchSink(plugins.Default.Sinks, fakeFunc("github.com/redis/go-redis/v9", "Client", "Del"))
	if !ok || s.Kind != "cache" || s.System != "Redis" || s.Op != "Del" {
		t.Fatalf("%+v", s)
	}
}

func TestNoiseResult(t *testing.T) {
	if _, ok := MatchSink(plugins.Default.Sinks, fakeFunc("github.com/redis/go-redis/v9", "StringCmd", "Result")); ok {
		t.Fatal("noise matched")
	}
}

func TestHTTPSinks(t *testing.T) {
	if _, ok := MatchSink(plugins.Default.Sinks, fakeFunc("net/http", "", "Get")); !ok {
		t.Fatal("http.Get not a sink")
	}
	if _, ok := MatchSink(plugins.Default.Sinks, fakeFunc("net/http", "", "HandleFunc")); ok {
		t.Fatal("http.HandleFunc is a sink")
	}
}

func TestAWSKind(t *testing.T) {
	s, ok := MatchSink(plugins.Default.Sinks, fakeFunc("github.com/aws/aws-sdk-go-v2/service/dynamodb", "Client", "PutItem"))
	if !ok || s.Kind != "db" || s.System != "AWS dynamodb" {
		t.Fatalf("%+v", s)
	}
}

func TestParseSinkFlag(t *testing.T) {
	r, err := ParseSinkFlag("github.com/acme/queue=mq:AcmeQ")
	if err != nil || r.Prefix != "github.com/acme/queue" || r.Kind != "mq" || r.System != "AcmeQ" {
		t.Fatal(r, err)
	}
	if _, err := ParseSinkFlag("bad"); err == nil {
		t.Fatal("want error")
	}
}

func TestCustomSinkWins(t *testing.T) {
	custom, _ := ParseSinkFlag("github.com/redis/go-redis=kv:MyRedis")
	s, _ := MatchSink(append([]SinkRule{custom}, plugins.Default.Sinks...), fakeFunc("github.com/redis/go-redis/v9", "Client", "Get"))
	if s.System != "MyRedis" {
		t.Fatal(s.System)
	}
}
