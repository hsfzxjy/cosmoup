package executor

import (
	"fmt"
	"path/filepath"

	"github.com/hsfzxjy/cosmoup/actions"
	"github.com/hsfzxjy/cosmoup/errprint"
	"github.com/hsfzxjy/cosmoup/util"
)

type Executor struct {
	actions []actions.Action
	workDir string
}

type ExecuteError struct {
	Action actions.Action
	Err    error
}

func (e *ExecuteError) Error() string {
	return fmt.Sprintf("failed to execute action %v", e.Action)
}

func (e *ExecuteError) Unwrap() error {
	return e.Err
}

func (e *ExecuteError) Desc() *errprint.Desc {
	return &errprint.Desc{
		Error: e,
		Text:  fmt.Sprintf("Failed to execute action at %q.", e.Action.DstPath()),
		Items: []errprint.Item{
			{
				Text:   "",
				Object: e.Action,
			},
		},
	}
}

func NewExecutor(actions []actions.Action, workDir string) *Executor {
	return &Executor{
		actions: actions,
		workDir: util.Must(filepath.Abs(workDir)),
	}
}

func (e *Executor) Execute() error {
	for _, action := range e.actions {
		if err := action.Execute(&workFSImpl{workDir: e.workDir}); err != nil {
			return &ExecuteError{
				Action: action,
				Err:    err,
			}
		}
	}
	return nil
}
