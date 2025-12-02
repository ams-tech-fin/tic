package tic

// Helpers de estilo ANSI simples (aplicam e resetam).

func Bold(t string) string {
	return "\x1b[1m" + t + "\x1b[0m"
}

func Dim(t string) string {
	return "\x1b[2m" + t + "\x1b[0m"
}

func Italic(t string) string {
	return "\x1b[3m" + t + "\x1b[0m"
}

func Underline(t string) string {
	return "\x1b[4m" + t + "\x1b[0m"
}

func Blink(t string) string {
	return "\x1b[5m" + t + "\x1b[0m"
}

func Reverse(t string) string {
	return "\x1b[7m" + t + "\x1b[0m"
}

func Strike(t string) string {
	return "\x1b[9m" + t + "\x1b[0m"
}

// ResetStyle só devolve o escape de reset.
func ResetStyle() string {
	return "\x1b[0m"
}
