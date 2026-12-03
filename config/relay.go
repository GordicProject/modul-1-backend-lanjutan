package config

import (
	"log/slog"
	"time"

	"github.com/hibiken/asynq"

	"api-students/app/repository"
	"api-students/app/service"
)

// RelayInterval membaca RELAY_INTERVAL_SECONDS dari .env.
// Nilai default 1 detik adalah pola standar outbox: singkat dan murah.
// Bilangan bulat dipilih agar RELAY_INTERVAL_SECONDS=500 tidak
// membuat loop relay berjalan 500 detik per tick.
func RelayInterval() time.Duration {
	return time.Duration(GetEnvInt("RELAY_INTERVAL_SECONDS", 1)) * time.Second
}

// RelayBatchSize membaca RELAY_BATCH_SIZE dari .env.
// Default 100 cocok untuk kelas kecil (mhsuji). Bilangan besar
// membuat satu relay lebih lama dan lebih sulit didata bila
// satu event macet.
func RelayBatchSize() int {
	return GetEnvInt("RELAY_BATCH_SIZE", 100)
}

// NewOutboxRelay merangkai relay outbox + Asynq client.
// Client adalah satu koneksi Redis: relay memakai untuk publish.
// Worker (di NewNotificationWorker) tidak memakai. Inspector
// adalah client admin terpisah untuk statistik endpoint
// /api/admin/notifikasi, jadi dua client ini tidak saling ganggu.
func NewOutboxRelay(
	logger *slog.Logger,
	outbox repository.OutboxRepository,
	tx *repository.TxManager,
	client *asynq.Client,
) *service.OutboxRelay {
	return service.NewOutboxRelay(
		outbox,
		tx,
		client,
		logger,
		RelayInterval(),
		RelayBatchSize(),
	)
}
