package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

// NotificationWorker mengerjakan task "notification:send".
type NotificationWorker struct {
	users         repository.UserRepository
	notifications repository.NotificationRepository
	tx            *repository.TxManager
	mailer        helper.Mailer
	// queue: enqueue task ke Asynq. Dipakai oleh relay outbox
	// (config.NewOutboxRelay), bukan oleh worker sendiri — worker
	// hanya consume dari Asynq. Ditegaskan di sini supaya main.go
	// tidak perlu merangkai relay terpisah; cukup satu client.
	queue  TaskEnqueuer
	logger *slog.Logger
}

func NewNotificationWorker(
	users repository.UserRepository,
	notifications repository.NotificationRepository,
	tx *repository.TxManager,
	mailer helper.Mailer,
	queue TaskEnqueuer,
	logger *slog.Logger,
) *NotificationWorker {
	return &NotificationWorker{users: users, notifications: notifications,
		tx: tx, mailer: mailer, queue: queue, logger: logger}
}

// HandleSend: return error biasa = minta Asynq retry nanti; error yang
// MEMBUNGKUS asynq.SkipRetry = jangan di-retry (tidak mungkin berhasil).
// Handler harus IDEMPOTEN (Asynq hanya menjamin at-least-once).
//
// Mendukung dua jenis event:
//   - EnrollmentEvent (created/dropped/swapped): satu task per mahasiswa.
//   - QuotaEvent (course.quota_changed): satu task per mahasiswa yang
//     terdaftar di kelas; CourseService mem-fan-out menjadi beberapa
//     baris outbox, satu per user_id.
//
// Kedua-duanya menyimpan user_id di payload. Idempotency key adalah
// pasangan (outbox_id, user_id) (UNIQUE pada tabel notifications),
// jadi dua task berbeda boleh mengirim ke user yang sama selama
// outbox_id-nya berbeda, tetapi task yang sama tidak tercatat dua kali.
func (w *NotificationWorker) HandleSend(ctx context.Context, t *asynq.Task) error {
	var job model.NotificationJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return fmt.Errorf("%w: payload task rusak: %v", asynq.SkipRetry, err)
	}

	// Cabang berdasarkan event_type: unmarshal payload ke struct yang
	// sesuai, ambil user, bangun pesan. user_id di-ambangkan untuk
	// Claim setelahnya.
	var msg model.Message
	var userID int
	switch job.EventType {
	case model.EventCourseQuotaChanged:
		var qe model.QuotaEvent
		if err := json.Unmarshal(job.Payload, &qe); err != nil {
			return fmt.Errorf("%w: payload kuota %d rusak: %v", asynq.SkipRetry, job.OutboxID, err)
		}
		userID = qe.UserID
		user, err := w.users.FindByID(ctx, qe.UserID)
		if errors.Is(err, repository.ErrNotFound) {
			// Akun sudah dihapus. Retry tidak akan memunculkannya.
			return fmt.Errorf("%w: user %d tidak ditemukan", asynq.SkipRetry, qe.UserID)
		}
		if err != nil {
			return err // database bermasalah: layak di-retry
		}
		msg = BuildQuotaMessage(qe, user)
	default:
		var en model.EnrollmentEvent
		if err := json.Unmarshal(job.Payload, &en); err != nil {
			return fmt.Errorf("%w: payload event %d rusak: %v", asynq.SkipRetry, job.OutboxID, err)
		}
		userID = en.UserID
		user, err := w.users.FindByID(ctx, en.UserID)
		if errors.Is(err, repository.ErrNotFound) {
			// Akun sudah dihapus. Retry tidak akan memunculkannya.
			return fmt.Errorf("%w: user %d tidak ditemukan", asynq.SkipRetry, en.UserID)
		}
		if err != nil {
			return err // database bermasalah: layak di-retry
		}
		buildMsg, buildErr := BuildMessage(job.EventType, en, user)
		if buildErr != nil {
			return fmt.Errorf("%w: %v", asynq.SkipRetry, buildErr)
		}
		msg = buildMsg
	}

	// Cek-usang (D.4.4 Opsi B): outbox_id yang kita pegang sudah melewati
	// outbox_id terbaru yang tercatat untuk user ini? Artinya event yang
	// lebih baru sudah diproses lebih dulu; email ini usang dan dilewati.
	// Dipasang SEBELUM Claim agar baris usang tidak tercatat, dan SEBELUM
	// kirim agar tidak ada email ganda. Cek di luar transaction (pool)
	// — hanya untuk keputusan logika, bukan aksi.
	latest, err := w.notifications.MaxOutboxID(ctx, userID)
	if err != nil {
		return err // database bermasalah: layak di-retry
	}
	if job.OutboxID < latest {
		retry, _ := asynq.GetRetryCount(ctx)
		w.logger.Info("event_stale",
			slog.Int64("outbox_id", job.OutboxID),
			slog.Int64("latest_outbox_id", latest),
			slog.String("event", job.EventType),
			slog.Int("user_id", userID),
			slog.Int("retry", retry))
		return nil // usang = tidak gagal; Asynq menandai completed, tidak archived
	}

	alreadySent := false
	err = w.tx.WithTxOnce(ctx, func(tx repository.DBTX) error {
		// Claim dan pengiriman dalam SATU transaction:
		// - kirim gagal  -> claim ikut batal -> attempt berikutnya masih bisa kirim
		// - kirim sukses -> claim di-commit  -> attempt berikutnya tidak kirim lagi
		// Unique constraint (outbox_id, user_id) mencegah dua task berbeda
		// mengirim ke user yang sama untuk outbox_id yang sama (fan-out
		// event kuota: satu task per user). Bila Claim mengembalikan
		// (false, nil) berarti pasangan ini sudah pernah tercatat — tidak
		// ada email kedua yang dikirim.
		claimed, err := w.notifications.WithTx(tx).Claim(ctx, model.Notification{
			OutboxID: job.OutboxID, UserID: userID, Channel: "email",
			Subject: msg.Subject, Body: msg.Body,
		})
		if err != nil {
			return err
		}
		if !claimed {
			alreadySent = true
			return nil
		}
		if err := w.mailer.Send(ctx, msg); err != nil {
			return err // claim + MarkSent ikut rollback; attempt berikutnya masih bisa kirim
		}
		return w.notifications.WithTx(tx).MarkSent(ctx, job.OutboxID, userID)
	})

	if errors.Is(err, helper.ErrPermanentDelivery) {
		// SkipRetry harus DIBUNGKUS dengan %w (dicek lewat errors.Is).
		return fmt.Errorf("%w: %v", asynq.SkipRetry, err)
	}
	if err != nil {
		return err
	}

	retry, _ := asynq.GetRetryCount(ctx)
	w.logger.Info("notification_processed",
		slog.Int64("outbox_id", job.OutboxID),
		slog.String("event", job.EventType),
		slog.Int("user_id", userID),
		slog.Int("retry", retry),
		slog.Bool("already_sent", alreadySent))
	return nil
}
