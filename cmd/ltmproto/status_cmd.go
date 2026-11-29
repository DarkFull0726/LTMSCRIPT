package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"ltmproto/install"
)

func cmdStatus(args []string) {
	var rows []string
	rows = append(rows, dim(padRight("PROTOCOLO", 13)+padRight("ESTADO", 17)+"PUERTO"))
	for _, p := range install.All() {
		rows = append(rows, padRight(bold(p.Name), 13)+padRight(stateBadge(install.ProtocolState(p.Name)), 17)+install.PortText(p.Name))
	}
	if h := install.LoadHost(); h != "" {
		rows = append(rows, "", dim("host de los enlaces: ")+cyan(h))
	}
	box("Estado de los protocolos", rows)
}

func cmdUninstall(args []string) {
	fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
	only := fs.String("only", "", "protocolos a quitar, separados por coma")
	all := fs.Bool("all", false, "quita todos los protocolos")
	self := fs.Bool("self", false, "con --all, quita también ltmproto, el alias menu y el temporizador")
	purge := fs.Bool("purge", false, "además purga los paquetes de apt que instaló (stunnel4, dropbear, wireguard...)")
	_ = fs.Parse(args)
	if os.Geteuid() != 0 {
		fatalf("desinstalar necesita root")
	}
	if !*all && *only == "" {
		fatalf("uso: ltmproto uninstall --only xray,zivpn   |   --all [--self] [--purge]")
	}
	want := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	for _, p := range install.All() {
		if !*all && !want[p.Name] {
			continue
		}
		if install.ProtocolState(p.Name) == "no instalado" {
			continue
		}
		fmt.Printf("  %s quitando %s ... ", dim("•"), bold(p.Name))
		if err := install.Uninstall(p.Name, *purge); err != nil {
			fmt.Println(red("✘ FALLÓ:"), err)
		} else {
			fmt.Println(green("✔ ok"))
		}
	}
	if *all && *self {
		install.UninstallCore()
		okLine("ltmproto, alias y temporizador quitados")
		infoLine(dim("las cuentas SSH creadas siguen siendo usuarios del sistema (bórralas con `userdel`)"))
	}
}

func init() {
	registerCommand("status", "muestra qué protocolos están instalados y activos", cmdStatus)
	registerCommand("uninstall", "quita protocolos (--only a,b | --all [--self] [--purge])", cmdUninstall)
}
