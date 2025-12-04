package driver

import (
	"context"
	"io"
	"os"

	"github.com/ams-tech-fin/scriba"
)

type ConsoleDriver struct {
	out io.Writer
}

func NewConsoleDriver(out io.Writer) *ConsoleDriver {
	if out == nil {
		out = os.Stdout
	}
	return &ConsoleDriver{out: out}
}

func (d *ConsoleDriver) Write(_ context.Context, _ scriba.Entry, formatted []byte) error {
	if len(formatted) == 0 || formatted[len(formatted)-1] != '\n' {
		formatted = append(formatted, '\n')
	}

	_, err := d.out.Write(formatted)
	return err
}
