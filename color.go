package tic

// ┌─┴─┴─┴─┴─┴─┴─┴─┴─┐
// 🭲○  ♦ AMS TIC ♦   🭲
// └─┬─┬─┬─┬─┬─┬─┬─┬─┘

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Color int

const (
	ColorBlack Color = iota
	ColorWhite
	ColorRed
	ColorCyan
	ColorPurple
	ColorGreen
	ColorBlue
	ColorYellow
	ColorOrange
	ColorBrown
	ColorLightRed
	ColorDarkGray
	ColorMediumGray
	ColorLightGreen
	ColorLightBlue
	ColorLightGray
	ColorLightPurple
	ColorDarkPurple
	ColorC64BG // NOVA
	ColorC64FG
	ColorA800BG // NOVA
	ColorA800FG
)

type ColorEntry struct {
	Color Color
	Name  string
}

var ColorList = []ColorEntry{
	{ColorBlack, "Black"},
	{ColorWhite, "White"},
	{ColorRed, "Red"},
	{ColorCyan, "Cyan"},
	{ColorPurple, "Purple"},
	{ColorGreen, "Green"},
	{ColorBlue, "Blue"},
	{ColorYellow, "Yellow"},
	{ColorOrange, "Orange"},
	{ColorBrown, "Brown"},
	{ColorLightRed, "LightRed"},
	{ColorDarkGray, "DarkGray"},
	{ColorMediumGray, "MediumGray"},
	{ColorLightGreen, "LightGreen"},
	{ColorLightBlue, "LightBlue"},
	{ColorLightGray, "LightGray"},
	{ColorLightPurple, "LightPurple"},
	{ColorDarkPurple, "DarkPurple"},
	{ColorC64BG, "C64BG"},
	{ColorC64FG, "C64FG"},
	{ColorA800BG, "A800BG"},
	{ColorA800FG, "A800FG"},
}

// writer padrão da lib
var out io.Writer = os.Stdout

func SetOutput(w io.Writer) {
	if w == nil {
		out = os.Stdout
		return
	}
	out = w
}

func ResetOutput() {
	out = os.Stdout
}

// ----------------------------------------
// ANSI MAPPER (16-color + 256-color)
// ----------------------------------------

// ansiFgSeq retorna a sequência numérica de foreground (sem \x1b[ / m).
func ansiFgSeq(c Color) string {
	// Cores em 256-color
	switch c {
	case ColorOrange:
		// Laranja VIC-II
		return "38;5;208"
	case ColorBrown:
		// Marrom VIC-II aproximado
		return "38;5;130"
	case ColorLightPurple:
		return "38;5;135" // lilás moderno
	case ColorDarkPurple:
		return "38;5;54" // ROXO ESCURO
	case ColorC64BG:
		return "38;5;18"
	case ColorC64FG:
		return "38;5;63"
	case ColorA800BG:
		return "38;5;23"
	case ColorA800FG:
		return "38;5;43"
	}

	// Purple VIC-II real → usar 38;5;93 (roxo saturado)
	if c == ColorPurple {
		return "38;5;93"
	}

	// Demais cores em 16-color
	base := map[Color]int{
		ColorBlack:      30,
		ColorWhite:      97,
		ColorRed:        31,
		ColorCyan:       36,
		ColorPurple:     35,
		ColorGreen:      32,
		ColorBlue:       34,
		ColorYellow:     33,
		ColorLightRed:   91,
		ColorDarkGray:   90,
		ColorMediumGray: 37,
		ColorLightGreen: 92,
		ColorLightBlue:  94,
		ColorLightGray:  37,
	}

	code := base[c]
	return strconv.Itoa(code)
}

// ansiBgSeq retorna a sequência numérica de background (sem \x1b[ / m).
func ansiBgSeq(c Color) string {
	// 256-color: converte 38;5;X em 48;5;X
	if c == ColorOrange || c == ColorBrown || c == ColorPurple || c == ColorLightPurple || c == ColorDarkPurple {
		return strings.Replace(ansiFgSeq(c), "38;", "48;", 1)
	}

	if c == ColorC64BG || c == ColorC64FG || c == ColorA800FG || c == ColorA800BG {
		return strings.Replace(ansiFgSeq(c), "38;", "48;", 1)
	}

	fg := ansiFgSeq(c)
	n, _ := strconv.Atoi(fg)

	if n >= 30 && n <= 37 {
		return strconv.Itoa(40 + (n - 30))
	}
	if n >= 90 && n <= 97 {
		return strconv.Itoa(100 + (n - 90))
	}

	return "49" // bg default
}

// ----------------------------------------
// CONTROLE DE ESTADO DO TERMINAL
// ----------------------------------------

func SetFg(c Color) {
	fmt.Fprintf(out, "\x1b[%sm", ansiFgSeq(c))
}

func SetBg(c Color) {
	fmt.Fprintf(out, "\x1b[%sm", ansiBgSeq(c))
}

// Reset reseta todos os atributos (cores + estilos).
func Reset() {
	fmt.Fprint(out, "\x1b[0m")
}

// Alias semântico
func ResetAll() { Reset() }

// ResetFg reseta só o foreground para o default do terminal.
func ResetFg() {
	fmt.Fprint(out, "\x1b[39m")
}

// ResetBg reseta só o background para o default do terminal.
func ResetBg() {
	fmt.Fprint(out, "\x1b[49m")
}

// ResetScreenBg reseta fundo da tela inteira e limpa.
func ResetScreenBg() {
	fmt.Print("\x1b[49m\x1b[2J\x1b[H")
}

// ClearScreenWithBg pinta a tela inteira com uma cor VIC-II.
func ClearScreenWithBg(c Color) {
	SetBg(c)
	fmt.Print("\x1b[2J\x1b[H")
}

func ClearScreen() {
	fmt.Print("\x1b[2J\x1b[H")
}

// PrintLine imprime uma linha com fg/bg e reseta tudo no final.
func PrintLine(line string, fg Color, bg Color) {
	SetBg(bg)
	SetFg(fg)
	fmt.Fprintln(out, line)
	Reset()
}

// ----------------------------------------
// HELPERS DE ALTO NÍVEL (RETORNAM STRING)
// ----------------------------------------

func WithColors(text string, fg Color, bg Color) string {
	return fmt.Sprintf("\x1b[%s;%sm%s\x1b[0m",
		ansiFgSeq(fg),
		ansiBgSeq(bg),
		text,
	)
}

func ColorText(text string, fg Color) string {
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", ansiFgSeq(fg), text)
}

func ColorBg(text string, bg Color) string {
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", ansiBgSeq(bg), text)
}

func Colorize(text string, fg Color, bg Color) string {
	return fmt.Sprintf("\x1b[%s;%sm%s\x1b[0m",
		ansiFgSeq(fg),
		ansiBgSeq(bg),
		text,
	)
}

// regex que captura TODAS as sequências ANSI (cores, estilos, cursor, 256-colors)
var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// StripANSI remove todos os estilos e cores ANSI da string e retorna apenas o texto puro.
func StripANSI(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

func ansi256ToRGB(n int) (int, int, int) {
	switch {
	case n < 16:
		// system colors aproximadas
		base := []struct{ r, g, b int }{
			{0, 0, 0},       // 0
			{128, 0, 0},     // 1
			{0, 128, 0},     // 2
			{128, 128, 0},   // 3
			{0, 0, 128},     // 4
			{128, 0, 128},   // 5
			{0, 128, 128},   // 6
			{192, 192, 192}, // 7
			{128, 128, 128}, // 8
			{255, 0, 0},     // 9
			{0, 255, 0},     // 10
			{255, 255, 0},   // 11
			{0, 0, 255},     // 12
			{255, 0, 255},   // 13
			{0, 255, 255},   // 14
			{255, 255, 255}, // 15
		}
		c := base[n]
		return c.r, c.g, c.b

	case n >= 16 && n <= 231:
		// cubo 6x6x6
		n -= 16
		r := n / 36
		g := (n % 36) / 6
		b := n % 6

		toVal := func(v int) int {
			if v == 0 {
				return 0
			}
			return 55 + 40*v
		}

		return toVal(r), toVal(g), toVal(b)

	default:
		// escala de cinza
		gray := 8 + 10*(n-232)
		return gray, gray, gray
	}
}

// imprime tabela ANSI 256 com ♦, RGB e "38;5;N"
func PrintANSI256Table() {
	for i := 0; i < 256; i++ {
		r, g, b := ansi256ToRGB(i)
		code := fmt.Sprintf("38;5;%d", i)

		fmt.Printf(
			"\x1b[%sm♦\x1b[0m  %3d  rgb(%3d,%3d,%3d)   %s\n",
			code, i, r, g, b, code,
		)
	}
}
