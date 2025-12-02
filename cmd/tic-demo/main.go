package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ams-tech-fin/tic"
	"golang.org/x/term"

	"crypto/rand"
	"math/big"
)

// CryptoRandomInt returns a cryptographically secure random number between min and max (inclusive).
func CryptoRandomInt(min, max int) (int, error) {
	if min > max {
		return 0, fmt.Errorf("min cannot be greater than max")
	}

	// total range
	rng := max - min + 1

	// cryptographically secure value between 0 and rng-1
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(rng)))
	if err != nil {
		return 0, err
	}

	return min + int(nBig.Int64()), nil
}

var Colors = tic.ColorList

func GetTermSize() (int, int, error) {
	return term.GetSize(int(os.Stdout.Fd()))
}

func TerminalWidth() (int, error) {
	width, _, err := GetTermSize()
	return width, err
}

func TerminalHeight() (int, error) {
	_, height, err := GetTermSize()
	return height, err
}

func centerText(text string) string {
	textRaw := tic.StripANSI(text)
	size, _ := TerminalWidth()
	return strings.Repeat(" ", (size-len(textRaw))/2) + text
}

func centerSpecialText(text string, fakesize int) string {
	size, _ := TerminalWidth()
	return strings.Repeat(" ", (size-fakesize)/2) + text
}

func colorTest() {
	maxIndexColor := len(Colors) - 1
	width, height, _ := GetTermSize()
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			index, _ := CryptoRandomInt(0, maxIndexColor)
			//fmt.Print(tic.ColorText("█", Colors[index].Color))
			fmt.Print(tic.Blink(tic.ColorText("_", Colors[index].Color)))
		}
		fmt.Print("\n")

	}
	time.Sleep(3 * time.Second)
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			index, _ := CryptoRandomInt(0, maxIndexColor)
			fmt.Print(tic.ColorText("█", Colors[index].Color))
			//fmt.Print(tic.ColorText("_", Colors[index].Color))
		}
		fmt.Print("\n")

	}

}

func main() {
	// Paint entire screen with VIC-II blue and clear
	tic.SetBg(tic.ColorC64BG)
	tic.SetFg(tic.ColorC64FG)
	tic.ClearScreenWithBg(tic.ColorC64BG)
	heroDemo(tic.ColorC64FG, tic.ColorC64BG, "C64")
	time.Sleep(2 * time.Second)

	tic.SetBg(tic.ColorA800BG)
	tic.SetFg(tic.ColorA800FG)
	tic.ClearScreenWithBg(tic.ColorA800BG)
	heroDemo(tic.ColorA800FG, tic.ColorA800BG, "A800")
	time.Sleep(2 * time.Second)

	tic.SetBg(tic.ColorBlack)
	tic.SetFg(tic.ColorGreen)
	tic.ClearScreenWithBg(tic.ColorBlack)
	heroDemo(tic.ColorGreen, tic.ColorBlack, "CRT")
	time.Sleep(2 * time.Second)

	// Reset screen background to default, clear
	tic.ResetScreenBg()
	tic.ResetAll()
	fmt.Println(centerText("TIC – VIC-II Color Showroom"))
	fmt.Println("---------------------------")
	fmt.Println()

	colorShowroom()

	fmt.Println()
	fmt.Println("TIC – Style helpers showroom")
	fmt.Println("----------------------------")
	fmt.Println()

	styleShowroom()

	fmt.Println()
	fmt.Println("TIC – Style builder demo")
	fmt.Println("------------------------")
	fmt.Println()

	builderShowroom()

	fmt.Println()
	tic.ResetAll()
	fmt.Println("Demo completed.")
	time.Sleep(5 * time.Second)

	tic.ResetAll()
	tic.ClearScreen()

	colorTest()
	time.Sleep(5 * time.Second)

	tic.PrintANSI256Table()

}

// Initial banner with colored background
func heroDemo(fg, bg tic.Color, title string) {
	tic.SetFg(fg)

	fmt.Println()
	fmt.Println(centerText(tic.Bold(tic.ColorText("AMS TIC – Showroom", fg))))
	tic.SetBg(bg)
	fmt.Println()
	fmt.Println()

	fmt.Println(tic.Bold(tic.ColorText(centerSpecialText("┌─┴─┴─┴─┴─┴─┴─┴─┴─┐", 19), fg)))
	tic.SetBg(bg)
	fmt.Println(tic.Bold(tic.ColorText(centerSpecialText("🭲○  ♦ AMS TIC ♦   🭲", 19), fg)))
	tic.SetBg(bg)
	fmt.Println(tic.Bold(tic.ColorText(centerSpecialText("└─┬─┬─┬─┬─┬─┬─┬─┬─┘", 19), fg)))
	tic.SetBg(bg)
	fmt.Println()
	fmt.Println()
	fmt.Println(`Theme: `, title)
	fmt.Println(centerText(tic.Bold(tic.ColorText("©2025 - AMS SOFT", fg))))
	fmt.Println()

	tic.SetFg(fg)
	tic.SetBg(bg)
}

// VIC-II color showroom: FG and BG
func colorShowroom() {

	fmt.Printf("%-12s  %-22s  %-22s\n", "Color", "Foreground Sample", "Background Sample")
	fmt.Printf("%-12s  %-22s  %-22s\n", "------------", "----------------------", "----------------------")

	for _, ce := range Colors {
		fg := tic.ColorText(" FG SAMPLE ", ce.Color)
		bg := tic.ColorBg(" BG SAMPLE ", ce.Color)
		fmt.Printf("%s %-12s  %-22s  %-22s\n", tic.ColorText("■", ce.Color), ce.Name, fg, bg)
	}
}

// Style helpers showroom (bold, blink, reverse, strike, etc.)
func styleShowroom() {
	base := "AMS TIC style"

	fmt.Println("Bold:      ", tic.Bold(base))
	fmt.Println("Dim:       ", tic.Dim(base))
	fmt.Println("Italic:    ", tic.Italic(base))
	fmt.Println("Underline: ", tic.Underline(base))
	fmt.Println("Blink:     ", tic.Blink(base))
	fmt.Println("Reverse:   ", tic.Reverse(base))
	fmt.Println("Strike:    ", tic.Strike(base))

	// Combination with color:
	colored := tic.ColorText("Colored + Bold", tic.ColorLightGreen)
	fmt.Println("Combo:     ", tic.Bold(colored))
}

// Style builder demo
func builderShowroom() {
	line1 := tic.Style().
		Fg(tic.ColorLightGreen).
		Bg(tic.ColorBlack).
		Bold().
		Sprint("SUCCESS: connected to VIC-II bus")

	line2 := tic.Style().
		Fg(tic.ColorLightRed).
		Bg(tic.ColorBlack).
		Bold().
		Underline().
		Sprint("ERROR: illegal opcode")

	line3 := tic.Style().
		Fg(tic.ColorCyan).
		Bg(tic.ColorBlack).
		Italic().
		Sprint("INFO: AMS TIC demo ready")

	line4 := tic.Style().
		Fg(tic.ColorBlack).
		Bg(tic.ColorYellow).
		Reverse().
		Strike().
		Sprint("WARN: deprecated register")

	fmt.Println(line1)
	fmt.Println(line2)
	fmt.Println(line3)
	fmt.Println(line4)
}
