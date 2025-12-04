package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chim "github.com/go-chi/chi/v5/middleware"

	"github.com/ams-tech-fin/scriba"
	"github.com/ams-tech-fin/scriba/driver"
	"github.com/ams-tech-fin/scriba/formatter"
	"github.com/ams-tech-fin/scriba/scriba_chi"
)

func main() {
	ctx := context.Background()

	// Usando pretty com TIC (mas pode trocar por JSONFormatter)
	pretty := formatter.NewPrettyFormatterWithTheme(formatter.TICDefaultTheme())

	logger := scriba.New(
		scriba.WithMinLevel(scriba.LevelDebug),
		scriba.WithBaseFields(
			scriba.F("app", "scriba-chi-demo"),
			scriba.F("env", "dev"),
		),
		scriba.WithDriver(
			driver.NewConsoleDriver(os.Stdout),
			pretty,
			scriba.LevelDebug,
		),
	)

	r := chi.NewRouter()

	// Middlewares padrão do chi
	r.Use(chim.RequestID)
	r.Use(chim.RealIP)

	// Middlewares de scriba
	r.Use(scriba_chi.Recoverer(logger))
	r.Use(scriba_chi.RequestLogger(logger))

	// Rota de teste
	r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		reqLogger := scriba_chi.FromCtx(r.Context(), logger)

		reqLogger.Info(r.Context(), "handling /hello",
			scriba.F("foo", "bar"),
		)

		fmt.Fprintln(w, "hello world")
	})

	logger.Info(ctx, "server started", scriba.F("port", 8080))
	http.ListenAndServe(":8080", r)
}
