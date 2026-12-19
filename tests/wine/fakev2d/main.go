// Ventoy2Disk.exe falso para las pruebas con Wine: imita el modo VTOYCLI
// (anota los parámetros, escribe cli_percent.txt y cli_done.txt en la carpeta
// actual y termina). Se compila con -H windowsgui, como el original.
package main

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.WriteFile("args.txt", []byte(strings.Join(os.Args[1:], " ")), 0o644)
	for p := 0; p <= 100; p += 20 {
		os.WriteFile("cli_percent.txt", []byte(strconv.Itoa(p)), 0o644)
		time.Sleep(400 * time.Millisecond)
	}
	done := "0\n"
	if os.Getenv("FAKE_FAIL") != "" {
		done = "1\n"
	}
	os.WriteFile("cli_done.txt", []byte(done), 0o644)
}
