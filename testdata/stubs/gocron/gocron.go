// Package gocron is a minimal stand-in used by routeflow tests.
package gocron

import "time"

type JobDefinition interface{ setup() }
type Task func()
type Job interface{}
type JobOption func()

type def struct{}

func (def) setup() {}

func CronJob(crontab string, withSeconds bool) JobDefinition { return def{} }
func DurationJob(duration time.Duration) JobDefinition       { return def{} }
func NewTask(function any, parameters ...any) Task           { return nil }

type Scheduler interface {
	NewJob(JobDefinition, Task, ...JobOption) (Job, error)
}

type scheduler struct{}

func (scheduler) NewJob(JobDefinition, Task, ...JobOption) (Job, error) { return nil, nil }

func NewScheduler() (Scheduler, error) { return scheduler{}, nil }
