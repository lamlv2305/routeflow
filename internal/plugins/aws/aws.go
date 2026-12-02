// Package aws marks AWS SDK v2 service calls as I/O, named and kinded by service.
package aws

import (
	"strings"

	"routeflow/internal/model"
	"routeflow/internal/rules"
)

const prefix = "github.com/aws/aws-sdk-go-v2/service/"

var Plugin = rules.Plugin{
	Name: prefix, Tested: false,
	Sinks: []rules.Sink{{Prefix: prefix, Kind: "aws", System: "AWS", OnMatch: service}},
}

var kinds = map[string]string{
	"dynamodb": "db", "sqs": "mq", "sns": "mq", "kinesis": "mq", "eventbridge": "mq", "s3": "storage",
}

func service(path string, s *model.Sink) {
	svc, _, _ := strings.Cut(strings.TrimPrefix(path, prefix), "/")
	s.System = "AWS " + svc
	if k, ok := kinds[svc]; ok {
		s.Kind = k
	}
}
