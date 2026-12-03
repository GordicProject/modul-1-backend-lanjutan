// Alat uji Modul 11 (C.5): membuat N salinan task notifikasi dari satu
// event outbox, untuk membuktikan idempotency handler.
//
//	go run ./tools/redeliver -outbox 42 -copies 5
//
// Salinan dibuat dengan TaskID "outbox-<id>-copy-<i>" agar tidak bentrok
// dengan TaskID asli ("outbox-<id>") yang pernah dibuat relay, sehingga
// Redis menerimanya semua.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/model"
	"api-students/config"
)

func main() {
	config.LoadEnv()

	outboxID := flag.Int64("outbox", 0, "id baris outbox yang disalin")
	copies := flag.Int("copies", 1, "jumlah salinan task")
	flag.Parse()

	if *outboxID == 0 {
		log.Fatal("flag -outbox wajib diisi")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.GetEnv("DB_USER", "postgres"),
		config.GetEnv("DB_PASSWORD", ""),
		config.GetEnv("DB_HOST", "localhost"),
		config.GetEnv("DB_PORT", "5432"),
		config.GetEnv("DB_NAME", "praktikum_backend"),
		config.GetEnv("DB_SSLMODE", "disable"),
	))
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer pool.Close()

	// Ambil event aslinya dari outbox (payload mentah diteruskan apa adanya).
	var e model.OutboxEvent
	err = pool.QueryRow(ctx,
		`SELECT id, event_type, payload, created_at FROM outbox WHERE id = $1`,
		*outboxID,
	).Scan(&e.ID, &e.EventType, &e.Payload, &e.CreatedAt)
	if err != nil {
		log.Fatalf("event outbox %d tidak ditemukan: %v", *outboxID, err)
	}

	job, err := json.Marshal(model.NotificationJob{
		OutboxID: e.ID, EventType: e.EventType, Payload: e.Payload,
	})
	if err != nil {
		log.Fatalf("menyusun payload task: %v", err)
	}

	client := asynq.NewClient(config.RedisOpt())
	defer client.Close()

	var enqueued, conflicts int
	for i := 1; i <= *copies; i++ {
		task := asynq.NewTask(model.TaskSendNotification, job,
			// TaskID unik per salinan: tidak menabrak TaskID relay
			// ("outbox-<id>") maupun salinan lain.
			asynq.TaskID(fmt.Sprintf("outbox-%d-copy-%d", e.ID, i)),
			asynq.Queue(model.QueueNotifications),
			asynq.MaxRetry(5),
		)
		if _, err := client.EnqueueContext(ctx, task); err != nil {
			conflicts++
			log.Printf("enqueue salinan %d: %v", i, err)
			continue
		}
		enqueued++
	}

	log.Printf("redeliver: outbox %d — %d task di-enqueue, %d ditolak (taskID bentrok)",
		e.ID, enqueued, conflicts)
}
