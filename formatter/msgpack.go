package formatter

import (
	"github.com/vmihailenco/msgpack/v5"

	"github.com/ams-tech-fin/scriba"
)

type MsgPackFormatter struct{}

func NewMsgPackFormatter() *MsgPackFormatter {
	return &MsgPackFormatter{}
}

type msgpackEntry struct {
	Time    int64          `msgpack:"time"`
	Level   string         `msgpack:"level"`
	Message string         `msgpack:"message"`
	Fields  map[string]any `msgpack:"fields,omitempty"`
	Err     string         `msgpack:"err,omitempty"`
	TraceID string         `msgpack:"trace_id,omitempty"`
	SpanID  string         `msgpack:"span_id,omitempty"`
}

func (f *MsgPackFormatter) Format(e scriba.Entry) ([]byte, error) {
	fields := make(map[string]any, len(e.Fields))
	for _, fld := range e.Fields {
		fields[fld.Key] = fld.Value
	}

	me := msgpackEntry{
		Time:    e.Time.UnixMilli(),
		Level:   e.Level.String(),
		Message: e.Message,
		Fields:  fields,
	}

	if e.Err != nil {
		me.Err = e.Err.Error()
	}
	if e.TraceID != "" {
		me.TraceID = e.TraceID
	}
	if e.SpanID != "" {
		me.SpanID = e.SpanID
	}

	return msgpack.Marshal(me)
}
