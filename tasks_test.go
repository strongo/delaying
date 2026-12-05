package delaying

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestWithTaskName(t *testing.T) {
	p := WithTaskName("q", "/p", 5*time.Second, "task-1")
	if p.Queue() != "q" || p.Path() != "/p" || p.Delay() != 5*time.Second {
		t.Fatalf("unexpected params: %+v", p)
	}
	if got := TaskName(p); got != "task-1" {
		t.Errorf("TaskName() = %q, want task-1", got)
	}
}

func TestWithTaskName_panics(t *testing.T) {
	for name, fn := range map[string]func(){
		"empty_name":     func() { WithTaskName("q", "/p", 0, " ") },
		"invalid_params": func() { WithTaskName("", "/p", 0, "n") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			fn()
		})
	}
}

func TestTaskName_unnamed(t *testing.T) {
	if got := TaskName(With("q", "/p", 0)); got != "" {
		t.Errorf("TaskName() = %q, want empty", got)
	}
	if got := TaskName(nil); got != "" {
		t.Errorf("TaskName(nil) = %q, want empty", got)
	}
}

func TestIsTaskExists(t *testing.T) {
	if !IsTaskExists(ErrTaskExists) {
		t.Error("direct")
	}
	if !IsTaskExists(fmt.Errorf("enqueue: %w", ErrTaskExists)) {
		t.Error("wrapped")
	}
	if IsTaskExists(errors.New("other")) || IsTaskExists(nil) {
		t.Error("false positive")
	}
}

type fakeInspector struct {
	info   TaskInfo
	exists bool
	err    error
}

func (f fakeInspector) GetTask(_ context.Context, _, _ string) (TaskInfo, bool, error) {
	return f.info, f.exists, f.err
}

func TestTaskInspector(t *testing.T) {
	var ti TaskInspector = fakeInspector{info: TaskInfo{Name: "n", State: TaskStateScheduled}, exists: true}
	info, ok, err := ti.GetTask(context.Background(), "q", "n")
	if err != nil || !ok || info.State != TaskStateScheduled {
		t.Errorf("got %+v %v %v", info, ok, err)
	}
}
