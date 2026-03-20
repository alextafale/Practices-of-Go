package main

import "fmt"

type Cuenta struct {
	nombre string
	saldo  int
}

func (c *Cuenta) Depositar(monto int) {
	c.saldo += monto
}

func main() {
	cuenta := Cuenta{
		nombre: "Alejandro",
		saldo:  1000,
	}
	cuenta.Depositar(100)
	fmt.Println(cuenta.saldo)

}
