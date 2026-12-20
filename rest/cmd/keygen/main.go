package main

import (
	"fmt"

	"aidanwoods.dev/go-paseto"
)

func main() {
	secret := paseto.NewV4AsymmetricSecretKey()
	fmt.Printf("sessions.privateKey: %s\n", secret.ExportHex())
	fmt.Printf("sessions.publicKey: %s\n", secret.Public().ExportHex())
}
