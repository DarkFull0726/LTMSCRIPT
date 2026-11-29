package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ltmproto/install"
)

var stdin = bufio.NewReader(os.Stdin)

func ask(prompt, def string) string {
	if def != "" {
		fmt.Printf("%s %s %s ", cyan("❯"), prompt, dim("["+def+"]:"))
	} else {
		fmt.Printf("%s %s: ", cyan("❯"), prompt)
	}
	line, _ := stdin.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func confirm(prompt string) bool {
	a := strings.ToLower(ask(prompt+dim(" (s/n)"), "n"))
	return a == "s" || a == "si" || a == "sí" || a == "y" || a == "yes"
}

func pause() {
	fmt.Print("\n" + dim("  ENTER para volver...") + " ")
	_, _ = stdin.ReadString('\n')
}

// guarded corre una acción del menú: si un subcomando llama a fatalf, en vez de cerrar el programa
// entero se muestra el error y se vuelve al menú.
func guarded(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			if m, ok := r.(menuError); ok {
				fmt.Println()
				failLine(string(m))
				pause()
				return
			}
			panic(r)
		}
	}()
	fn()
}

type menuError string

var inMenu bool

// screen limpia la pantalla y dibuja el logo con la ruta de menús (ej. "Cuentas").
func screen(path string) {
	fmt.Print("\033[2J\033[H")
	banner(install.Version)
	if path != "" {
		fmt.Println(dim("  ") + cyan("Menú") + dim(" › ") + bold(path))
		fmt.Println()
	}
}

type menuItem struct {
	key, label string
	run        func()
}

// runMenu muestra un menú y repite hasta que el usuario elige volver (0) o salir (q).
func runMenu(path, title string, items []menuItem, back string) {
	for {
		screen(path)
		rows := make([]string, 0, len(items)+1)
		for _, it := range items {
			rows = append(rows, cyan(it.key)+dim(" ›")+" "+it.label)
		}
		rows = append(rows, "", cyan("0")+dim(" ›")+" "+dim(back))
		box(title, rows)
		fmt.Println()
		choice := ask(bold("Opción"), "")
		if choice == "0" || choice == "q" {
			return
		}
		for _, it := range items {
			if it.key == choice {
				fmt.Println()
				guarded(it.run)
			}
		}
	}
}

func cmdMenu(args []string) {
	if os.Geteuid() != 0 {
		fatalf("el menú necesita root (usa sudo)")
	}
	inMenu = true
	runMenu("", "Menú principal", []menuItem{
		{"1", "Protocolos  " + dim("instalar, estado, quitar"), protocolsMenu},
		{"2", "Cuentas     " + dim("crear, listar, renovar, borrar"), accountsMenu},
		{"3", "Sistema     " + dim("actualizar, versión, desinstalar"), systemMenu},
	}, "Salir")
	fmt.Println(dim("  hasta luego"))
}

func protocolsMenu() {
	runMenu("Protocolos", "Protocolos", []menuItem{
		{"1", "Instalar TODOS", func() { cmdInstall([]string{"--all"}); pause() }},
		{"2", "Instalar uno o varios", func() {
			if names := pickProtocols("Instalar"); len(names) > 0 {
				cmdInstall([]string{"--only", strings.Join(names, ",")})
			}
			pause()
		}},
		{"3", "Estado de los protocolos", func() { cmdStatus(nil); pause() }},
		{"4", "Quitar uno o varios", func() {
			if names := pickProtocols("Quitar"); len(names) > 0 && confirm("¿Quitar "+strings.Join(names, ", ")+"?") {
				cmdUninstall([]string{"--only", strings.Join(names, ",")})
			}
			pause()
		}},
	}, "Volver")
}

// pickProtocols lista los protocolos con su estado y deja elegir por número o por nombre.
func pickProtocols(verb string) []string {
	all := install.All()
	rows := make([]string, 0, len(all))
	for i, p := range all {
		rows = append(rows, padRight(cyan(strconv.Itoa(i+1)), 3)+padRight(bold(p.Name), 13)+stateBadge(install.ProtocolState(p.Name)))
	}
	box(verb+": elige protocolos", rows)
	fmt.Println(dim("  números o nombres separados por coma · a = todos"))
	sel := ask("Cuáles", "")
	if sel == "" {
		return nil
	}
	if sel == "a" {
		var out []string
		for _, p := range all {
			out = append(out, p.Name)
		}
		return out
	}
	var out []string
	for _, tok := range strings.FieldsFunc(sel, func(r rune) bool { return r == ',' || r == ' ' }) {
		if n, err := strconv.Atoi(tok); err == nil && n >= 1 && n <= len(all) {
			out = append(out, all[n-1].Name)
		} else if _, ok := install.MetaOf(tok); ok {
			out = append(out, tok)
		} else {
			failLine("no conozco \"" + tok + "\"")
		}
	}
	return out
}

func accountsMenu() {
	runMenu("Cuentas", "Cuentas", []menuItem{
		{"1", "Crear cuenta", createAccount},
		{"2", "Listar cuentas", func() {
			us, err := install.ListUsers()
			switch {
			case err != nil:
				failLine(err.Error())
			case len(us) == 0:
				infoLine("no hay cuentas")
			default:
				printUserTable(us)
			}
			pause()
		}},
		{"3", "Renovar cuenta", func() {
			name := ask("Nombre de la cuenta", "")
			days, _ := strconv.Atoi(ask("Días a sumar", "30"))
			if exp, err := install.RenewUser(name, days); err != nil {
				failLine(err.Error())
			} else {
				okLine("vence el " + green(exp))
			}
			pause()
		}},
		{"4", "Borrar cuenta", func() {
			name := ask("Nombre de la cuenta a borrar", "")
			if name != "" && confirm("¿Seguro que borras "+bold(name)+"?") {
				if err := install.DeleteUser(name); err != nil {
					failLine(err.Error())
				} else {
					okLine("cuenta borrada")
				}
			}
			pause()
		}},
		{"5", "Borrar cuentas vencidas ahora", func() {
			removed, err := install.CleanupExpired()
			okLine(fmt.Sprintf("borradas: %d %s", len(removed), strings.Join(removed, ", ")))
			if err != nil {
				failLine(err.Error())
			}
			pause()
		}},
	}, "Volver")
}

func createAccount() {
	rows := make([]string, 0, len(install.Protos))
	for i, t := range install.Protos {
		rows = append(rows, cyan(strconv.Itoa(i+1))+dim(" ›")+" "+t)
	}
	box("Tipo de cuenta", rows)
	proto := ask("Tipo (número o nombre)", "1")
	if n, err := strconv.Atoi(proto); err == nil && n >= 1 && n <= len(install.Protos) {
		proto = install.Protos[n-1]
	}
	name := ask("Nombre", "")
	days, _ := strconv.Atoi(ask("Días de validez", "30"))
	pass := ""
	if proto == "ssh" || proto == "zivpn" || proto == "xray-trojan" {
		pass = ask("Contraseña "+dim("(vacío = generar)"), "")
	}
	u, lines, err := install.AddUser(proto, name, days, pass)
	fmt.Println()
	if err != nil {
		failLine(err.Error())
	} else {
		printCreated(u, lines, pass == "" && u.Proto == "ssh")
	}
	pause()
}

func systemMenu() {
	runMenu("Sistema", "Sistema", []menuItem{
		{"1", "Buscar y aplicar actualización", func() { cmdUpdate(nil); pause() }},
		{"2", "Versión instalada", func() { cmdVersion(); pause() }},
		{"3", "Quitar TODO (protocolos, alias, temporizador)", func() {
			if confirm(red("¿Quitar TODOS los protocolos y ltmproto?")) {
				cmdUninstall([]string{"--all", "--self"})
			}
			pause()
		}},
	}, "Volver")
}

func cmdVersion() {
	infoLine("ltmproto " + bold(install.Version))
}

func init() {
	registerCommand("menu", "menú interactivo (también se abre al escribir: menu)", cmdMenu)
}
