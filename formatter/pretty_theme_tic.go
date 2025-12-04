package formatter

import (
	"github.com/ams-tech-fin/tic"
)

func TICDefaultTheme() *PrettyTheme {
	// time: cinza, levemente dim
	timeStyle := func(s string) string {
		return tic.Style().
			Fg(tic.ColorMediumGray).
			Dim().
			Sprint(s)
	}

	levelStyle := func(s string) string {
		sb := tic.Style()

		switch s {
		case "DEBUG":
			sb.Fg(tic.ColorLightBlue).Dim()
		case "INFO":
			sb.Fg(tic.ColorLightGreen)
		case "WARN":
			sb.Fg(tic.ColorYellow)
		case "ERROR":
			sb.Fg(tic.ColorRed)
		case "FATAL":
			sb.Fg(tic.ColorLightRed).Bold().Underline()
		default:
			sb.Fg(tic.ColorWhite)
		}

		return sb.Bold().Sprint(s)
	}

	messageStyle := func(s string) string {
		return tic.Style().
			Fg(tic.ColorCyan).
			Sprint(s)
	}

	fieldKeyStyle := func(s string) string {
		return tic.Style().
			Fg(tic.ColorLightGray).
			Bold().
			Sprint(s)
	}

	fieldValueStyle := func(s string) string {
		return tic.Style().
			Fg(tic.ColorLightBlue).
			Sprint(s)
	}

	errorStyle := func(s string) string {
		return tic.Style().
			Fg(tic.ColorLightRed).
			Bold().
			Sprint(s)
	}

	return &PrettyTheme{
		Time:       timeStyle,
		Level:      levelStyle,
		Message:    messageStyle,
		FieldKey:   fieldKeyStyle,
		FieldValue: fieldValueStyle,
		Error:      errorStyle,

		ResetAll: func() string { return tic.ResetStyle() },
	}
}
