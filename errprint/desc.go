package errprint

import (
	"errors"
	"fmt"

	"github.com/hsfzxjy/cosmoup/speclang"
)

type Item struct {
	Text   string
	Object speclang.SourceDirectiver
}

type Desc struct {
	Error error
	Text  string
	Items []Item
}

type Descer interface {
	Desc() *Desc
}

type PrintFunc func(any, ...any)

func Print(err error, errf, printf PrintFunc) {
	desc := err.(Descer).Desc()
	errf(desc.Text)
	printf("")
	for _, item := range desc.Items {
		if item.Text != "" {
			printf(item.Text)
		}
		directives := []*speclang.Directive{}
		d := item.Object.SourceDirective()
		for d != nil {
			directives = append(directives, d)
			pkg := d.Pkg()
			d = pkg.SourceDirective()
		}
		printf("Traceback (most recent directive last):")
		for i := len(directives) - 1; i >= 0; i-- {
			d := directives[i]
			pos := d.Pos()
			printf(fmt.Sprintf("  File %q, line %d", pos.Name, pos.Line))
			printf("    " + d.Source())
		}
		printf("")
	}
	errf("Error Details:")
	logError(desc.Error, errf)
}

func logError(err error, logf func(any, ...any)) {
	if err == nil {
		return
	}
	// Recursively unwrap and print the error and its causes
	logf(fmt.Sprintf("  [Error] %s", err.Error()))
	for {
		unwrapped := errors.Unwrap(err)
		if unwrapped == nil {
			break
		}
		logf(fmt.Sprintf("  [Cause] %s", unwrapped.Error()))
		err = unwrapped
	}
}
