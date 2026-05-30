package main

import (
	"fmt"
)

type Host struct {
	IP     string
	Activo bool
}

type Puerto struct {
	Numero int
	Estado string
}

func mostrarBanner() {
	fmt.Println(`
███╗   ██╗███████╗████████╗ ██████╗ ██╗   ██╗ █████╗ ██████╗ ██████╗
████╗  ██║██╔════╝╚══██╔══╝██╔════╝ ██║   ██║██╔══██╗██╔══██╗██╔══██╗
██╔██╗ ██║█████╗     ██║   ██║  ███╗██║   ██║███████║██████╔╝██║  ██║
██║╚██╗██║██╔══╝     ██║   ██║   ██║██║   ██║██╔══██║██╔══██╗██║  ██║
██║ ╚████║███████╗   ██║   ╚██████╔╝╚██████╔╝██║  ██║██║  ██║██████╔╝
╚═╝  ╚═══╝╚══════╝   ╚═╝    ╚═════╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝
`)
}

func menu() {
	fmt.Println("\n===== MENÚ PRINCIPAL =====")
	fmt.Println("1. Escaneo de Red")
	fmt.Println("2. Escaneo de Puertos")
	fmt.Println("3. Guardar Reporte")
	fmt.Println("4. Salir")
}

func escaneoRed() {
	fmt.Println("\n[SIMULACIÓN] Escaneando red...")
	hosts := []Host{
		{"192.168.1.1", true},
		{"192.168.1.10", true},
		{"192.168.1.20", false},
	}

	for _, h := range hosts {
		fmt.Printf("IP: %-15s Estado: %v\n", h.IP, h.Activo)
	}
}

func escaneoPuertos() {
	fmt.Println("\n[SIMULACIÓN] Escaneando puertos...")

	puertos := []Puerto{
		{22, "Abierto"},
		{80, "Abierto"},
		{443, "Abierto"},
		{3306, "Cerrado"},
	}

	for _, p := range puertos {
		fmt.Printf("Puerto %-5d %s\n", p.Numero, p.Estado)
	}
}

func guardarReporte() {
	fmt.Println("\n[SIMULACIÓN] Reporte guardado.")
}

func main() {
	var opcion int

	mostrarBanner()

	for {
		menu()

		fmt.Print("Seleccione una opción: ")
		fmt.Scan(&opcion)

		switch opcion {
		case 1:
			escaneoRed()
		case 2:
			escaneoPuertos()
		case 3:
			guardarReporte()
		case 4:
			fmt.Println("Saliendo...")
			return
		default:
			fmt.Println("Opción inválida.")
		}
	}
}