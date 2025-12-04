package formatter

import (
	"bytes"
	"fmt"
	"time"

	"github.com/ams-tech-fin/scriba"
)

// StyleFunc aplica estilo/cor em uma string.
type StyleFunc func(string) string

// PrettyTheme define como estilizar cada parte do log.
type PrettyTheme struct {
	Time       StyleFunc
	Level      StyleFunc
	Message    StyleFunc
	FieldKey   StyleFunc
	FieldValue StyleFunc
	Error      StyleFunc
	ResetAll   func() string // usado se o sistema de cor precisar reset manual
}

type PrettyFormatter struct {
	TimeFormat    string
	Theme         *PrettyTheme
	DisableColors bool
}

func NewPrettyFormatter() *PrettyFormatter {
	return &PrettyFormatter{
		TimeFormat: time.RFC3339,
	}
}

func NewPrettyFormatterWithTheme(theme *PrettyTheme) *PrettyFormatter {
	return &PrettyFormatter{
		TimeFormat: time.RFC3339,
		Theme:      theme,
	}
}

func (f *PrettyFormatter) style(s string, fn StyleFunc) string {
	if f.DisableColors || f.Theme == nil || fn == nil {
		return s
	}
	return fn(s)
}

func (f *PrettyFormatter) Format(e scriba.Entry) ([]byte, error) {
	var buf bytes.Buffer

	timeStr := e.Time.Format(f.TimeFormat)
	levelStr := e.Level.String()
	msgStr := e.Message

	timeStr = f.style(timeStr, f.Theme.Time)
	levelStr = f.style(levelStr, f.Theme.Level)
	msgStr = f.style(msgStr, f.Theme.Message)

	fmt.Fprintf(&buf, "[%s] %-5s %s",
		timeStr,
		levelStr,
		msgStr,
	)

	for _, field := range e.Fields {
		k := f.style(field.Key, f.Theme.FieldKey)
		v := f.style(fmt.Sprint(field.Value), f.Theme.FieldValue)
		fmt.Fprintf(&buf, " %s=%s", k, v)
	}

	if e.Err != nil {
		errStr := f.style(e.Err.Error(), f.Theme.Error)
		fmt.Fprintf(&buf, " err=%s", errStr)
	}

	if f.Theme != nil && f.Theme.ResetAll != nil && !f.DisableColors {
		buf.WriteString(f.Theme.ResetAll())
	}

	buf.WriteByte('\n')
	return buf.Bytes(), nil
}
