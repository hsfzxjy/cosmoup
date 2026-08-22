package actions

import (
	"fmt"

	"github.com/hsfzxjy/cosmoup/errprint"
	"github.com/hsfzxjy/cosmoup/pkgs"
	"github.com/hsfzxjy/cosmoup/speclang"
)

type Action interface {
	DstPath() pkgs.VirtualPath
	Execute(workFS WorkFS) error
	SourceDirective() *speclang.Directive
}

type AliasAction struct {
	Dst       pkgs.VirtualPath
	Src       pkgs.VirtualPath
	Directive *speclang.Directive
}

func (a *AliasAction) DstPath() pkgs.VirtualPath            { return a.Dst }
func (a *AliasAction) SourceDirective() *speclang.Directive { return a.Directive }
func (a *AliasAction) Execute(workFS WorkFS) error {
	return workFS.Alias(a.Src, a.Dst)
}
func (a *AliasAction) String() string {
	return fmt.Sprintf("AliasAction{Dst: %q, Src: %q}", a.Dst, a.Src)
}

type LinkAction struct {
	Dst       pkgs.VirtualPath
	Src       pkgs.VirtualPath
	Pkg       pkgs.Pkg
	Directive *speclang.Directive
}

func (a *LinkAction) DstPath() pkgs.VirtualPath            { return a.Dst }
func (a *LinkAction) SourceDirective() *speclang.Directive { return a.Directive }
func (a *LinkAction) Execute(workFS WorkFS) error {
	return workFS.Link(PkgEntry{FS: a.Pkg.PkgFS(), Path: a.Src}, a.Dst)
}
func (a *LinkAction) String() string {
	return fmt.Sprintf("LinkAction{Dst: %q, Src: %q, Pkg: %q}", a.Dst, a.Src, a.Pkg.Name())
}

type CopyAction struct {
	Dst       pkgs.VirtualPath
	Src       pkgs.VirtualPath
	Pkg       pkgs.Pkg
	Directive *speclang.Directive
}

func (a *CopyAction) DstPath() pkgs.VirtualPath            { return a.Dst }
func (a *CopyAction) SourceDirective() *speclang.Directive { return a.Directive }
func (a *CopyAction) Execute(workFS WorkFS) error {
	return workFS.Copy(PkgEntry{FS: a.Pkg.PkgFS(), Path: a.Src}, a.Dst)
}
func (a *CopyAction) String() string {
	return fmt.Sprintf("CopyAction{Dst: %q, Src: %q, Pkg: %q}", a.Dst, a.Src, a.Pkg.Name())
}

type NewFileAction struct {
	Dst       pkgs.VirtualPath
	File      OutputFile
	Directive *speclang.Directive
}

func (a *NewFileAction) DstPath() pkgs.VirtualPath            { return a.Dst }
func (a *NewFileAction) SourceDirective() *speclang.Directive { return a.Directive }
func (a *NewFileAction) Execute(workFS WorkFS) error {
	return workFS.WriteFile(a.File, a.Dst)
}
func (a *NewFileAction) String() string {
	return fmt.Sprintf("NewFileAction{Dst: %q}", a.Dst)
}

type DetectConflictsError struct {
	Action1, Action2 Action
}

func (e *DetectConflictsError) Error() string {
	return fmt.Sprintf("conflicting actions at %q and %q", e.Action1.DstPath(), e.Action2.DstPath())
}

func (e *DetectConflictsError) Desc() *errprint.Desc {
	return &errprint.Desc{
		Error: e,
		Text:  fmt.Sprintf("Conflicting actions at %q and %q", e.Action1.DstPath(), e.Action2.DstPath()),
		Items: []errprint.Item{
			{
				Text:   fmt.Sprintf("Action 1 writes to %q", e.Action1.DstPath()),
				Object: e.Action1.SourceDirective(),
			},
			{
				Text:   fmt.Sprintf("Action 2 writes to %q", e.Action2.DstPath()),
				Object: e.Action2.SourceDirective(),
			},
		},
	}
}

func DetectConflicts(actions []Action) error {
	// make sure no two actions write to the same dstPath, and no action writes to a dstPath that is a prefix of another action's dstPath
	taken := make(map[pkgs.VirtualPath]Action)
	for _, action := range actions {
		dst := action.DstPath()
		if action2, exists := taken[dst]; exists {
			return &DetectConflictsError{
				Action1: action,
				Action2: action2,
			}
		}
		for prefix := range dst.Prefixes() {
			if action2, exists := taken[prefix]; exists {
				return &DetectConflictsError{
					Action1: action,
					Action2: action2,
				}
			}
		}
		taken[dst] = action
	}
	return nil
}
