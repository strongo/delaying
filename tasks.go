package delaying

import (
	"context"
	"errors"
	"strings"
	"time"
)

// ErrTaskExists is returned by EnqueueWork/EnqueueWorkMulti when a task with
// the same explicit name was already created (Cloud Tasks ALREADY_EXISTS).
// Use IsTaskExists to test for it, as implementations may wrap it.
var ErrTaskExists = errors.New("delaying: task with this name already exists")

// IsTaskExists reports whether err is, or wraps, ErrTaskExists.
func IsTaskExists(err error) bool {
	return errors.Is(err, ErrTaskExists)
}

// NamedParams is an optional extension of Params carrying an explicit task name.
// Implementations that support named tasks read it via TaskName.
type NamedParams interface {
	Params
	TaskName() string
}

type namedParams struct {
	params
	taskName string
}

func (p namedParams) TaskName() string { return p.taskName }

// WithTaskName is like With but gives the task an explicit name (used for
// de-duplication) in addition to the delay. Panics if name is blank.
func WithTaskName(queue, path string, delay time.Duration, name string) Params {
	if strings.TrimSpace(name) == "" {
		panic("task name is empty")
	}
	return namedParams{params: With(queue, path, delay).(params), taskName: name}
}

// TaskName returns the explicit task name of p, or "" if p is nil or unnamed.
func TaskName(p Params) string {
	if np, ok := p.(NamedParams); ok {
		return np.TaskName()
	}
	return ""
}

// TaskState is the lifecycle state of a named task.
type TaskState string

const (
	TaskStateScheduled TaskState = "scheduled" // waiting for its schedule time
	TaskStateRunning   TaskState = "running"   // dispatched, awaiting a response
	TaskStateDone      TaskState = "done"      // finished or removed
)

// TaskInfo describes a named task.
type TaskInfo struct {
	Name         string
	State        TaskState
	ScheduleTime time.Time
}

// TaskInspector is an optional interface a Delayer implementation may also
// implement to look up a named task.
type TaskInspector interface {
	// GetTask reports whether the task exists; a missing task is (zero, false, nil).
	GetTask(c context.Context, queue, name string) (info TaskInfo, exists bool, err error)
}
