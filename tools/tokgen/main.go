// tools/tokgen: cetak access token untuk user (role) atau admin.
// pemakaian: go run ./tools/tokgen <role> <id> [username]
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
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		re := regexp.MustCompile(`(?m)^JWT_SECRET=(.+)$`)
		if m := re.FindStringSubmatch(string(data)); m != nil {
			secret = strings.TrimSpace(m[1])
		}
	}
	if secret == "" {
		fmt.Fprintln(os.Stderr, "JWT_SECRET kosong")
		os.Exit(1)
	}

	role := "user"
	id := 11
	username := "mhs001"
	if len(os.Args) > 1 {
		role = os.Args[1]
	}
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &id)
	}
	if len(os.Args) > 3 {
		username = os.Args[3]
	}

	m := helper.NewJWTManager(secret, "praktikum-backend", 30*time.Minute)
	tok, err := m.GenerateAccess(model.User{ID: id, Username: username, Role: role})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(tok)
}
