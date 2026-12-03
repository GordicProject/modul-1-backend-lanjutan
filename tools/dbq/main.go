// tools/dbq: query DB via pgx using env from .env
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	q := os.Getenv("Q")
	if q == "" {
		fmt.Fprintln(os.Stderr, "set Q env to a SQL query")
		os.Exit(1)
	}
	dsn := os.Getenv("DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "set DSN env to a postgres connection string")
		os.Exit(1)
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cfg:", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "conn:", err)
		return
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, q)
	if err != nil {
		fmt.Fprintln(os.Stderr, "query:", err)
		return
	}
	defer rows.Close()
	desc := rows.FieldDescriptions()
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			fmt.Fprintln(os.Stderr, "row:", err)
			continue
		}
		for i, v := range vals {
			fmt.Printf("%s=%v ", desc[i].Name, v)
		}
		fmt.Println()
	}
}
