package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Decoración de la terminal. Los colores solo salen si stdout es una terminal (y NO_COLOR no está puesto),
// así `ltmproto install --all > log.txt` o un pipe no se llenan de secuencias ESC.
var useColor = func() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("LTM_COLOR") == "1" {
		return true
	}
	st, err := os.Stdout.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}()

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func bold(s string) string   { return paint("1", s) }
func dim(s string) string    { return paint("2", s) }
func red(s string) string    { return paint("1;31", s) }
func green(s string) string  { return paint("1;32", s) }
func yellow(s string) string { return paint("1;33", s) }
func cyan(s string) string   { return paint("1;36", s) }
func blue(s string) string   { return paint("1;34", s) }

var ansiRe = regexp.MustCompile("\033\\[[0-9;]*m")

func visLen(s string) int { return utf8.RuneCountInString(ansiRe.ReplaceAllString(s, "")) }

func padRight(s string, n int) string {
	if d := n - visLen(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

const bannerArt = `
 ██╗     ████████╗███╗   ███╗
 ██║     ╚══██╔══╝████╗ ████║
 ██║        ██║   ██╔████╔██║
 ██║        ██║   ██║╚██╔╝██║
 ███████╗   ██║   ██║ ╚═╝ ██║
 ╚══════╝   ╚═╝   ╚═╝     ╚═╝`

func banner(version string) {
	for i, l := range strings.Split(strings.TrimPrefix(bannerArt, "\n"), "\n") {
		if i%2 == 0 {
			fmt.Println(cyan(l))
		} else {
			fmt.Println(blue(l))
		}
	}
	fmt.Println(dim(" gestor de protocolos VPN/SSH · ltmproto " + version + " · by DarkZFull"))
	fmt.Println()
}

// box dibuja un recuadro con título; el ancho se ajusta al contenido más largo.
func box(title string, lines []string) {
	w := visLen(title) + 2
	for _, l := range lines {
		if n := visLen(l); n > w {
			w = n
		}
	}
	fmt.Println(cyan("╭─ ") + bold(title) + cyan(" "+strings.Repeat("─", w-visLen(title)-1)+"╮"))
	for _, l := range lines {
		fmt.Println(cyan("│ ") + padRight(l, w) + cyan(" │"))
	}
	fmt.Println(cyan("╰" + strings.Repeat("─", w+2) + "╯"))
}

func stepHeader(i, n int, name string) {
	fmt.Printf("%s %s\n", cyan(fmt.Sprintf("[%d/%d]", i, n)), bold("▶ "+name))
}

func okLine(s string)   { fmt.Println("  " + green("✔") + " " + s) }
func failLine(s string) { fmt.Println("  " + red("✘") + " " + red(s)) }
func infoLine(s string) { fmt.Println("  " + dim("•") + " " + s) }

// stateBadge colorea el estado que devuelve install.ProtocolState.
func stateBadge(st string) string {
	switch {
	case st == "activo" || st == "active":
		return green("● " + st)
	case st == "no instalado":
		return dim("○ " + st)
	default:
		return yellow("◐ " + st)
	}
}

func section(title string) {
	fmt.Println()
	fmt.Println(cyan("━━ ") + bold(title) + " " + cyan(strings.Repeat("━", max(2, 52-visLen(title)))))
}
