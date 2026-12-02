// Package model holds the data types shared by every routeflow stage and
// written to routeflow.json.
package model

import "strings"

// Pos is a source position. File is relative to the module root with "/" separators.
type Pos struct {
	File string
	Line int
}

// FuncID identifies a func: "pkgpath.Func", "pkgpath.(*T).Method", "pkgpath.T.Method",
// or "<parent>$<n>" for the n-th func literal inside parent.
type FuncID string

type Endpoint struct {
	ID         string
	Kind       string // "http" | "grpc" | "connect" | "consumer" | "job"
	Router     string
	Method     string
	Path       string
	Handler    string
	Func       FuncID
	Factory    FuncID    `json:",omitempty"`
	Bound      []Binding `json:",omitempty"`
	Registered Pos
	Middleware []string
	CRUD       string
	Resource   string
	Touches    []Touch
	Responses  []Response
	Doc        string   `json:",omitempty"` // job description
	Topics     []string `json:",omitempty"` // consumer: topics or subjects read
	Group      string   `json:",omitempty"` // consumer group
	Schedule   []string `json:",omitempty"` // job: cron specs or intervals, as written
	Publishes  []string `json:",omitempty"` // topics this entry publishes to (any kind)
}

// Binding binds factory param Param to a func or a constant.
type Binding struct {
	Param int
	Func  FuncID `json:",omitempty"`
	Const string `json:",omitempty"`
}

type Func struct {
	ID        FuncID
	Name      string
	Pkg       string
	Recv      string
	Pos       Pos
	EndLine   int
	Layer     string
	Component string
	Params    []Param
	Results   []string
	Body      []Step
	Leaf      bool
	Source    string `json:",omitempty"`
}

type Param struct {
	Name   string
	Type   string
	IsFunc bool
	IsInt  bool
}

type StepKind string

const (
	StepCall   StepKind = "call"
	StepIf     StepKind = "if"
	StepSwitch StepKind = "switch"
	StepLoop   StepKind = "loop"
	StepReturn StepKind = "return"
	StepGo     StepKind = "go"
	StepDefer  StepKind = "defer"
	StepPanic  StepKind = "panic"
)

type Step struct {
	Kind   StepKind
	Pos    Pos
	Call   *Call  `json:",omitempty"`
	Assign string `json:",omitempty"`
	Cond   string `json:",omitempty"`
	Then   []Step `json:",omitempty"`
	Else   []Step `json:",omitempty"`
	Cases  []Case `json:",omitempty"`
	Body   []Step `json:",omitempty"`
	Values string `json:",omitempty"`
	IsErr  bool   `json:",omitempty"`
}

type Case struct {
	Label string
	Body  []Step
}

type CallKind string

const (
	CallModule    CallKind = "module"
	CallInterface CallKind = "interface"
	CallCallback  CallKind = "callback"
	CallClosure   CallKind = "closure"
	CallSink      CallKind = "sink"
	CallInput     CallKind = "input"
	CallResponse  CallKind = "response"
	CallDynamic   CallKind = "dynamic"
)

type Call struct {
	Kind        CallKind
	Text        string
	Callee      FuncID    `json:",omitempty"`
	Targets     []Target  `json:",omitempty"`
	Param       *ParamRef `json:",omitempty"`
	Closures    []ArgFunc `json:",omitempty"`
	Sink        *Sink     `json:",omitempty"`
	Status      int       `json:",omitempty"`
	StatusParam *ParamRef `json:",omitempty"`
	TopicParam  *ParamRef `json:",omitempty"` // mq publish: topic comes from this param
	Args        []ArgFact `json:",omitempty"`
	Code        string    `json:",omitempty"`
}

type ArgFunc struct {
	Arg  int
	Func FuncID
}

// ParamRef names a param by its owner func, so captured params are unambiguous.
type ParamRef struct {
	Func  FuncID
	Index int
}

type ArgFact struct {
	Arg   int
	Param *ParamRef `json:",omitempty"`
	Const string    `json:",omitempty"`
}

type Target struct {
	Func       FuncID
	Decorators []FuncID `json:",omitempty"`
	Alt        bool     `json:",omitempty"`
}

type Sink struct {
	Kind   string
	System string
	Op     string
	Detail string `json:",omitempty"`
	Topic  string `json:",omitempty"` // mq publish: topic or subject, when known
}

// IsPublish reports whether s sends a message to a queue or topic.
func (s *Sink) IsPublish() bool {
	if s == nil || s.Kind != "mq" {
		return false
	}
	for _, p := range []string{"Produce", "Publish", "Send", "WriteMessages"} {
		if strings.HasPrefix(s.Op, p) {
			return true
		}
	}
	return false
}

type Touch struct {
	Kind   string
	System string
	Op     string
}

type Response struct {
	Status int
	Label  string
	IsErr  bool
}

type Output struct {
	Version   int
	Module    string
	Endpoints []Endpoint
	Topics    []Topic `json:",omitempty"`
	Funcs     map[FuncID]*Func
	Warnings  []string
}

// Topic links the entries that publish to a topic with the consumers that read it.
type Topic struct {
	Name       string
	Publishers []string // endpoint IDs
	Consumers  []string // endpoint IDs
}
