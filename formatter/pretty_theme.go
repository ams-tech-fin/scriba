package formatter

// NoColorTheme é um tema que não aplica nenhuma cor/estilo.
func NoColorTheme() *PrettyTheme {
	plain := func(s string) string { return s }

	return &PrettyTheme{
		Time:       plain,
		Level:      plain,
		Message:    plain,
		FieldKey:   plain,
		FieldValue: plain,
		Error:      plain,
		ResetAll:   func() string { return "" },
	}
}
