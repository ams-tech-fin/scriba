package scriba

type Field struct {
	Key   string
	Value any
}

type Fields []Field

func F(key string, value any) Field {
	return Field{Key: key, Value: value}
}
