package scriba_chi

import (
	"context"

	"github.com/ams-tech-fin/scriba"
)

type loggerCtxKey struct{}

// WithLogger injeta o logger no contexto.
func WithLogger(ctx context.Context, l *scriba.Logger) context.Context {
	if l == nil {
		return ctx
	}
	return context.WithValue(ctx, loggerCtxKey{}, l)
}

// FromCtx pega o logger do contexto ou retorna o fallback.
func FromCtx(ctx context.Context, fallback *scriba.Logger) *scriba.Logger {
	if ctx == nil {
		return fallback
	}
	if l, ok := ctx.Value(loggerCtxKey{}).(*scriba.Logger); ok && l != nil {
		return l
	}
	return fallback
}
