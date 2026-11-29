package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"ltmproto/install"
)

func printLines(lines []string) {
	for _, l := range lines {
		for _, sub := range strings.Split(l, "\n") { // algunas líneas (config de WireGuard) traen saltos internos
			fmt.Println("  " + sub)
		}
	}
}

func printCreated(u install.User, lines []string, genPass bool) {
	var body []string
	body = append(body, bold(u.Name)+dim("  ·  "+u.Proto+"  ·  vence "+u.Expires))
	if genPass {
		body = append(body, yellow("la contraseña generada se muestra una sola vez"))
	}
	body = append(body, "")
	for _, l := range lines {
		body = append(body, strings.Split(l, "\n")...)
	}
	box("✔ Cuenta creada", body)
}

func printUserTable(us []install.User) {
	rows := []string{dim(padRight("NOMBRE", 22) + padRight("PROTOCOLO", 14) + padRight("VENCE", 12) + "ESTADO")}
	for _, u := range us {
		st := green("● ok")
		if install.IsExpired(u.Expires, time.Now()) {
			st = red("✘ VENCIDA")
		}
		rows = append(rows, padRight(bold(u.Name), 22)+padRight(u.Proto, 14)+padRight(u.Expires, 12)+st)
	}
	box(fmt.Sprintf("Cuentas (%d)", len(us)), rows)
}

func cmdUser(args []string) {
	if len(args) == 0 {
		userUsage()
		os.Exit(1)
	}
	if os.Geteuid() != 0 {
		fatalf("la gestión de cuentas necesita root")
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "add":
		fs := flag.NewFlagSet("user add", flag.ExitOnError)
		proto := fs.String("proto", "ssh", "tipo: "+strings.Join(install.Protos, " | "))
		days := fs.Int("days", 30, "días de validez")
		pass := fs.String("password", "", "contraseña (vacío = se genera una)")
		_ = fs.Parse(rest)
		if fs.NArg() != 1 {
			fatalf("uso: ltmproto user add [--proto ssh] [--days 30] [--password X] NOMBRE")
		}
		u, lines, err := install.AddUser(*proto, fs.Arg(0), *days, *pass)
		if err != nil {
			fatalf("%v", err)
		}
		printCreated(u, lines, *pass == "" && u.Proto == "ssh")
	case "list":
		us, err := install.ListUsers()
		if err != nil {
			fatalf("%v", err)
		}
		if len(us) == 0 {
			infoLine("no hay cuentas")
			return
		}
		printUserTable(us)
	case "del":
		if len(rest) != 1 {
			fatalf("uso: ltmproto user del NOMBRE")
		}
		if err := install.DeleteUser(rest[0]); err != nil {
			fatalf("%v", err)
		}
		okLine("cuenta borrada: " + bold(rest[0]))
	case "renew":
		fs := flag.NewFlagSet("user renew", flag.ExitOnError)
		days := fs.Int("days", 30, "días a sumar")
		_ = fs.Parse(rest)
		if fs.NArg() != 1 {
			fatalf("uso: ltmproto user renew [--days 30] NOMBRE")
		}
		exp, err := install.RenewUser(fs.Arg(0), *days)
		if err != nil {
			fatalf("%v", err)
		}
		okLine(fmt.Sprintf("renovada: %s vence el %s", bold(fs.Arg(0)), green(exp)))
	case "cleanup":
		removed, err := install.CleanupExpired()
		if len(removed) > 0 {
			okLine(fmt.Sprintf("borradas por vencimiento (%d): %s", len(removed), strings.Join(removed, ", ")))
		}
		if err != nil {
			fatalf("%v", err)
		}
	default:
		userUsage()
		os.Exit(1)
	}
}

func userUsage() {
	fmt.Println(`uso: ltmproto user <add|list|del|renew|cleanup> ...
  add [--proto ssh] [--days 30] [--password X] NOMBRE   crea una cuenta y muestra cómo conectar
  list                                                  lista cuentas y vencimientos
  del NOMBRE                                            borra una cuenta
  renew [--days 30] NOMBRE                              suma días
  cleanup                                               borra las vencidas (corre solo cada hora)
protocolos: ` + strings.Join(install.Protos, ", "))
}

func init() {
	registerCommand("user", "cuentas: add / list / del / renew / cleanup", cmdUser)
}
