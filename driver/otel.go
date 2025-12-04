package driver

import (
	"context"

	"github.com/ams-tech-fin/scriba"
)

// OTelEmitter deve ser implementado por quem integra com a lib OTEL real.
type OTelEmitter interface {
	Emit(ctx context.Context, entry scriba.Entry) error
}

type OTelDriver struct {
	emitter OTelEmitter
}

func NewOTelDriver(emitter OTelEmitter) *OTelDriver {
	return &OTelDriver{emitter: emitter}
}

func (d *OTelDriver) Write(ctx context.Context, entry scriba.Entry, _ []byte) error {
	// ignora o formatted, usa a Entry estruturada diretamente
	return d.emitter.Emit(ctx, entry)
}
