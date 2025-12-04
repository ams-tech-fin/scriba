package main

import (
	"context"
	"errors"
	"os"

	"github.com/ams-tech-fin/scriba"
	"github.com/ams-tech-fin/scriba/driver"
	"github.com/ams-tech-fin/scriba/formatter"
)

func main() {

	pretty := formatter.NewPrettyFormatterWithTheme(
		formatter.TICDefaultTheme(),
	)
	pretty.DisableColors = os.Getenv("SCRIBA_NO_COLOR") == "1"

	//pretty := formatter.NewJSONFormatter()

	logger := scriba.New(
		scriba.WithDriver(
			driver.NewConsoleDriver(os.Stdout),
			pretty,
			scriba.LevelDebug,
		),
	)

	logger.Info(context.Background(), "Info about",
		scriba.F("foo", "bar"),
	)
	logger.Debug(context.Background(), "Debug Message",
		scriba.F("foo", "bar"),
	)
	logger.Warn(context.Background(), "Warning!!!",
		scriba.F("foo", "bar"),
	)
	logger.Error(context.Background(), "Other Error", errors.New("other error"),
		scriba.F("foo", "bar"),
	)
	logger.Fatal(context.Background(), "Fatal Error", errors.New("fatal error"),
		scriba.F("foo", "bar"),
	)

}
