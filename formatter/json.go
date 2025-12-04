package formatter

import (
	"encoding/json"
	"time"

	"github.com/ams-tech-fin/scriba"
)

type JSONFormatter struct{}

func NewJSONFormatter() *JSONFormatter {
	return &JSONFormatter{}
}

type jsonEntry struct {
	Time    string         `json:"time"`
	Level   string         `json:"level"`
	Message string         `json:"message"`
	Fields  map[string]any `json:"fields,omitempty"`
	Err     string         `json:"err,omitempty"`
	TraceID string         `json:"trace_id,omitempty"`
	SpanID  string         `json:"span_id,omitempty"`
	Extra   map[string]any `json:"extra,omitempty"` // se quiser colocar mais coisa depois
}

func (f *JSONFormatter) Format(e scriba.Entry) ([]byte, error) {
	fields := make(map[string]any, len(e.Fields))
	for _, fld := range e.Fields {
		fields[fld.Key] = fld.Value
	}

	je := jsonEntry{
		Time:    e.Time.Format(time.RFC3339Nano),
		Level:   e.Level.String(),
		Message: e.Message,
		Fields:  fields,
	}

	if e.Err != nil {
		je.Err = e.Err.Error()
	}
	if e.TraceID != "" {
		je.TraceID = e.TraceID
	}
	if e.SpanID != "" {
		je.SpanID = e.SpanID
	}

	return json.Marshal(je)
}
