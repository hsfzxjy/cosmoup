package planner

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/hsfzxjy/cosmoup/actions"
	"github.com/hsfzxjy/cosmoup/errprint"
	"github.com/hsfzxjy/cosmoup/pkgs"
	"github.com/hsfzxjy/cosmoup/speclang"
	"github.com/hsfzxjy/cosmoup/util"
)

type stack[T any] struct {
	data []T
}

func (s *stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

func (s *stack[T]) Pop() T {
	top := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return top
}

func (s *stack[T]) Top() T {
	return s.data[len(s.data)-1]
}

func (s *stack[T]) IsEmpty() bool {
	return len(s.data) == 0
}

type blockContext struct {
	Script  *speclang.Script
	Package pkgs.Pkg
}

func (c blockContext) WithScript(script *speclang.Script) blockContext {
	return blockContext{
		Script:  script,
		Package: c.Package,
	}
}

func (c blockContext) WithPackage(pkg pkgs.Pkg) blockContext {
	return blockContext{
		Script:  c.Script,
		Package: pkg,
	}
}

type block struct {
	name    string
	context blockContext
	curD    *speclang.Directive
}

func newBlock(name string, context blockContext) *block {
	return &block{
		name:    name,
		context: context,
		curD:    nil,
	}
}

func (b *block) Package() pkgs.Pkg {
	return b.context.Package
}

func (b *block) CopyWithContext(ctx blockContext) block {
	return block{
		context: ctx,
		curD:    nil,
	}
}

type PlanError struct {
	planner *Planner
	wrapped error
}

func (e *PlanError) Unwrap() error {
	return e.wrapped
}

func (e *PlanError) Error() string {
	return "planner failed due to parsing error"
}

func (e *PlanError) Desc() *errprint.Desc {
	var items []errprint.Item
	if !e.planner.blockStack.IsEmpty() {
		items = append(items, errprint.Item{
			Text:   "",
			Object: e.planner.blockStack.Top().curD,
		})
	}
	return &errprint.Desc{
		Error: e,
		Text:  "Planner failed due to parsing error.",
		Items: items,
	}
}

type Planner struct {
	pkgResolver pkgs.Resolver
	rootPkgName string

	once    sync.Once
	actions []actions.Action
	err     error

	blockStack stack[*block]
}

func NewPlanner(pkgProvider pkgs.Resolver, rootPkgName string) *Planner {
	return &Planner{
		pkgResolver: pkgProvider,
		rootPkgName: rootPkgName,
	}
}

func (p *Planner) LogTraceback(log func(any, ...any)) {
	log("Traceback (most recent directive last):")
	for _, block := range p.blockStack.data {
		d := block.curD
		pos := d.Pos()
		log(fmt.Sprintf("  File %q, line %d", pos.Name, pos.Line))
		log("    " + d.Source())
	}
}

func (p *Planner) Plan(ctx context.Context) ([]actions.Action, error) {
	p.once.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				if err, ok := r.(error); ok {
					p.err = &PlanError{planner: p, wrapped: err}
				} else {
					panic(r)
				}
			}
		}()

		p.importPackage(ctx, p.rootPkgName, false, nil)
	})
	return p.actions, p.err
}

func (p *Planner) throw(err error) {
	panic(err)
}

func (p *Planner) throwf(format string, args ...any) {
	p.throw(fmt.Errorf(format, args...))
}

func (p *Planner) addAction(action actions.Action) {
	p.actions = append(p.actions, action)
}

func (p *Planner) resolvePackage(ctx context.Context, pkgName string, d *speclang.Directive) pkgs.Pkg {
	if pkgName == "." {
		return p.blockStack.Top().Package()
	}
	return util.Must(p.pkgResolver.ResolvePkg(ctx, pkgName, d))
}

func (p *Planner) importPackage(ctx context.Context, pkgName string, fsOnly bool, d *speclang.Directive) pkgs.Pkg {
	pkg := p.resolvePackage(ctx, pkgName, d)
	if !fsOnly {
		scripts := util.Must(pkg.Scripts())
		for _, script := range scripts {
			block := newBlock("", blockContext{}.WithPackage(pkg).WithScript(script))
			p.blockStack.Push(block)
			for _, directive := range script.Directives {
				p.planDirective(ctx, directive)
			}
			if p.blockStack.Pop() != block {
				p.throwf("unexpected end of file: potentially missing 'end' directive")
			}
		}
	}
	return pkg
}

// Valid directives:
// with <pkgName> [fs-only]
// end with
// alias <srcPath> <dstPath>
// link <pkgName> <srcPath> <dstPath>
// link <pkgName> <path> (shorthand for link <pkgName> <path> <path>)
// copy <pkgName> <srcPath> <dstPath>
// copy <pkgName> <path> (shorthand for copy <pkgName> <path> <path>)
// exec <pkgName> <srcPath> <dstPath>
// exec <pkgName> <path> (shorthand for exec <pkgName> <path> <path>)
// shexec <pkgName> <srcPath> <dstPath>
// shexec <pkgName> <path> (shorthand for shexec <pkgName> <path> <path>)
// import <pkgName>

var _directiveHandlers map[string]func(p *Planner, ctx context.Context, directive *speclang.Directive)

func init() {
	_directiveHandlers = map[string]func(p *Planner, ctx context.Context, directive *speclang.Directive){
		"with":   (*Planner).planDirectiveWith,
		"end":    (*Planner).planDirectiveEnd,
		"link":   (*Planner).planDirectiveLink,
		"alias":  (*Planner).planDirectiveAlias,
		"copy":   (*Planner).planDirectiveCopy,
		"exec":   (*Planner).planDirectiveExec,
		"shexec": (*Planner).planDirectiveShexec,
		"import": (*Planner).planDirectiveImport,
	}
}

func (p *Planner) planDirective(ctx context.Context, directive *speclang.Directive) {
	p.blockStack.Top().curD = directive
	if handler, ok := _directiveHandlers[directive.Verb]; ok {
		handler(p, ctx, directive)
	} else {
		p.throwf("unknown directive '%s'", directive.Verb)
	}
}

func (p *Planner) planDirectiveWith(ctx context.Context, directive *speclang.Directive) {
	curBlock := p.blockStack.Top()
	if len(directive.Args) > 1 {
		p.throwf("directive 'with' takes at most one argument, got %d", len(directive.Args))
	}
	fsOnly := false
	if len(directive.Args) == 1 {
		if directive.Args[0] != "fs-only" {
			p.throwf("directive 'with' takes at most one argument, which must be 'fs-only', got '%s'", directive.Args[0])
		}
		fsOnly = true
	}
	withPkg := p.importPackage(ctx, directive.Object, fsOnly, directive)
	block := newBlock("with", curBlock.context.WithPackage(withPkg))
	p.blockStack.Push(block)
}

func (p *Planner) planDirectiveEnd(ctx context.Context, directive *speclang.Directive) {
	curBlock := p.blockStack.Top()
	name := directive.Object
	if name == "" || name != curBlock.name {
		p.throwf("directive 'end' must specify the name of the block it is ending, got '%s', expected '%s'", name, curBlock.name)
	}
	p.blockStack.Pop()
}

func (p *Planner) planDirectiveImport(ctx context.Context, directive *speclang.Directive) {
	if len(directive.Args) != 0 {
		p.throwf("directive 'import' takes no arguments, got %d", len(directive.Args))
	}
	p.importPackage(ctx, directive.Object, false, directive)
}

// FS-related directives: link, copy, exec, shexec
// They all have the same syntax:
//
//	| <verb> <pkgName> <srcPath> <dstPath>
//	| <verb> <pkgName> <path> (shorthand for <verb> <pkgName> <path> <path>)
type fsDirectiveArgs struct {
	Pkg pkgs.Pkg
	Src pkgs.VirtualPath
	Dst pkgs.VirtualPath
}

func (p *Planner) parseFsDirectiveArgs(ctx context.Context, directive *speclang.Directive) fsDirectiveArgs {
	if len(directive.Args) == 0 {
		p.throwf("directive '%s' requires at least one argument, got 0", directive.Verb)
	}
	if len(directive.Args) > 2 {
		p.throwf("directive '%s' takes at most two arguments, got %d", directive.Verb, len(directive.Args))
	}
	src := directive.Args[0]
	dst := src
	if len(directive.Args) == 2 {
		dst = directive.Args[1]
	}
	srcPath := util.Must(pkgs.CanonicalizePath(src))
	dstPath := util.Must(pkgs.CanonicalizePath(dst))
	if strings.HasSuffix(string(dst), "%") {
		dstPath = pkgs.VirtualPath(strings.TrimSuffix(string(dst), "%") + string(src))
	}
	pkg := p.resolvePackage(ctx, directive.Object, directive)
	return fsDirectiveArgs{
		Pkg: pkg,
		Src: srcPath,
		Dst: dstPath,
	}
}

func (p *Planner) planDirectiveAlias(ctx context.Context, directive *speclang.Directive) {
	if len(directive.Args) != 1 {
		p.throwf("directive 'alias' takes exactly two arguments, got %d", len(directive.Args))
	}
	src := directive.Object
	dst := directive.Args[0]
	srcPath := util.Must(pkgs.CanonicalizePath(src))
	dstPath := util.Must(pkgs.CanonicalizePath(dst))
	p.addAction(&actions.AliasAction{
		Dst:       dstPath,
		Src:       srcPath,
		Directive: directive,
	})
}

func (p *Planner) planDirectiveLink(ctx context.Context, directive *speclang.Directive) {
	args := p.parseFsDirectiveArgs(ctx, directive)
	p.addAction(&actions.LinkAction{
		Dst:       args.Dst,
		Src:       args.Src,
		Pkg:       args.Pkg,
		Directive: directive,
	})
}

func (p *Planner) planDirectiveCopy(ctx context.Context, directive *speclang.Directive) {
	args := p.parseFsDirectiveArgs(ctx, directive)
	p.addAction(&actions.CopyAction{
		Dst:       args.Dst,
		Src:       args.Src,
		Pkg:       args.Pkg,
		Directive: directive,
	})
}

func (p *Planner) planDirectiveExec(ctx context.Context, directive *speclang.Directive) {
	args := p.parseFsDirectiveArgs(ctx, directive)
	exePath := util.Must(args.Pkg.PkgFS().LocalAbsPath(args.Src))
	p.addAction(&actions.NewFileAction{
		Dst:       args.Dst,
		File:      actions.NewSimpleOutputFile([]byte(getShTrampoline(exePath)), 0o555),
		Directive: directive,
	})
	// TODO: create a .bat file for Windows
	// p.addAction(&NewFileAction{
	// 	dstPath: must(canonicalizePath(dstPath)) + ".bat",
	// 	file:    &SimpleOutputFile{ /*TODO*/ },
	// })
}

func (p *Planner) planDirectiveShexec(ctx context.Context, directive *speclang.Directive) {
	args := p.parseFsDirectiveArgs(ctx, directive)
	p.addAction(&actions.CopyAction{
		Dst:       args.Dst,
		Src:       args.Src,
		Pkg:       args.Pkg,
		Directive: directive,
	})
	// TODO: add an .bat file for Windows
}
