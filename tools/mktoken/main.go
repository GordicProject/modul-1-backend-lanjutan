// tools/mktoken: buat access token admin untuk uji E2E manual.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"api-students/app/model"
	"api-students/helper"
)

func main() {
	secret := os.Getenv("SECRET")
	if secret == "" {
		data, err := os.ReadFile(".env")
		if err != nil {
			fatal(err)
		}
		re := regexp.MustCompile(`(?m)^JWT_SECRET=(.+)$`)
		if m := re.FindStringSubmatch(string(data)); m != nil {
			secret = strings.TrimSpace(m[1])
		}
	}
	if secret == "" {
		fatal("JWT_SECRET tidak ditemukan")
	}
	id := 2 // hacker (admin)
	username := "hacker"
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &id)
	}
	if len(os.Args) > 2 {
		username = os.Args[2]
	}
	m := helper.NewJWTManager(secret, "praktikum-backend", 30*time.Minute)
	tok, err := m.GenerateAccess(model.User{ID: id, Username: username, Role: "admin"})
	if err != nil {
		fatal(err)
	}
	fmt.Print(tok)
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}
