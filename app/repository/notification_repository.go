package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"api-students/app/model"
)

type NotificationRepository interface {
	WithTx(tx DBTX) NotificationRepository
	// Claim mencatat bahwa notifikasi untuk sebuah event akan dikirim.
	// Mengembalikan false bila event itu sudah pernah tercatat.
	Claim(ctx context.Context, n model.Notification) (bool, error)
	// MaxOutboxID mengembalikan outbox_id terbesar yang SUDAH TERKIRIM
	// (sent_at IS NOT NULL) untuk user ini; nol berarti belum ada.
	// Dipakai worker mengabaikan event yang sudah usang (D.4.4 Opsi B).
	// Baris yang belum terkirim (claim tercatat, sent_at masih NULL)
	// tidak ikut dihitung — task retry boleh melampaui claim yang tertinggal.
	MaxOutboxID(ctx context.Context, userID int) (int64, error)
	// MarkSent menandai notifikasi sebagai terkirim: set sent_at = now().
	// Dipanggil setelah mailer.Send sukses, masih di dalam WithTxOnce.
	MarkSent(ctx context.Context, outboxID int64, userID int) error
	FindByUser(ctx context.Context, userID, limit int) ([]model.Notification, error)
	Count(ctx context.Context) (int, error)
}

type notificationPostgresRepository struct{ db DBTX }

func NewNotificationRepository(db DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: db}
}

func (r *notificationPostgresRepository) WithTx(tx DBTX) NotificationRepository {
	return &notificationPostgresRepository{db: tx}
}

// Claim mencatat bahwa notifikasi untuk sebuah event akan dikirim.
// Idempotency key adalah PASANGAN (outbox_id, user_id), bukan outbox_id
// tunggal — Maksudnya:
//   - event KRS (per mahasiswa): satu task -> satu pasangan -> klaim satu kali
//   - event kuota (fan-out): satu baris outbox per mahasiswa -> satu task
//     per pasangan -> klaim satu kali untuk PASANGAN itu, tidak untuk
//     outbox_id secara keseluruhan
//
// (check-then-act, kalah oleh konkurensi: Modul 9) Bila worker lain memegang
// baris dengan pasangan (outbox_id, user_id) yang sama tetapi belum commit,
// pernyataan ini MENUNGGU sampai worker itu selesai — lalu melewatinya bila
// commit, atau melanjutkan bila rollback.
//
// Tanpa ON CONFLICT DO NOTHING, INSERT yang bertemu unique constraint
// notifications_outbox_user_unique (migration 009) mengembalikan error
// PostgreSQL 23505. Di sini error itu diterjemahkan menjadi (false, nil):
// pasangan ini sudah pernah dicatat, jadi worker tidak mengirim email lagi
// dan mengembalikan nil (Asynq menandai completed). Inilah mekanisme
// idempotensi di sisi consumer — Asynq hanya menjamin at-least-once.
func (r *notificationPostgresRepository) Claim(ctx context.Context, n model.Notification) (bool, error) {
	var id int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO notifications (outbox_id, user_id, channel, subject, body, sent_at)
		VALUES ($1, $2, $3, $4, $5, NULL)
		RETURNING id`,
		n.OutboxID, n.UserID, n.Channel, n.Subject, n.Body).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if pgErrorCode(err) == codeUniqueViolation {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("mencatat notifikasi: %w", err)
	}
	return true, nil
}

// MarkSent set sent_at = now() untuk notifikasi yang baru saja terkirim.
// Hanya dipanggil setelah mailer.Send sukses, masih di dalam WithTxOnce.
func (r *notificationPostgresRepository) MarkSent(ctx context.Context, outboxID int64, userID int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET sent_at = now()
		WHERE outbox_id = $1 AND user_id = $2 AND sent_at IS NULL`,
		outboxID, userID)
	if err != nil {
		return fmt.Errorf("menandai notifikasi terkirim: %w", err)
	}
	return nil
}

// FindByUser mengurutkan berdasarkan outbox_id (urutan EVENT), bukan id
// notifikasi (urutan DICATAT), karena worker mengerjakan task secara paralel.
func (r *notificationPostgresRepository) FindByUser(ctx context.Context, userID, limit int) ([]model.Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, outbox_id, user_id, channel, subject, body, sent_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY outbox_id DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("mengambil notifikasi: %w", err)
	}
	defer rows.Close()

	result := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.OutboxID, &n.UserID, &n.Channel,
			&n.Subject, &n.Body, &n.SentAt); err != nil {
			return nil, fmt.Errorf("membaca row notifikasi: %w", err)
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// MaxOutboxID memakai COALESCE supaya tabel kosong (atau user belum pernah
// menerima notifikasi) mengembalikan 0, bukan NULL yang tak bisa discan.
// Hanya menghitung baris SUDAH TERKIRIM (sent_at IS NOT NULL) — baris yang
// sudah di-claim tetapi email-nya belum sukses tidak dianggap "terbaru"
// sehingga task retry tidak terlanjur dilewati sebagai usang.
func (r *notificationPostgresRepository) MaxOutboxID(ctx context.Context, userID int) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(MAX(outbox_id), 0) FROM notifications WHERE user_id = $1 AND sent_at IS NOT NULL`,
		userID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("mengambil outbox_id terbaru user: %w", err)
	}
	return id, nil
}

func (r *notificationPostgresRepository) Count(ctx context.Context) (int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications`).Scan(&total); err != nil {
		return 0, fmt.Errorf("menghitung notifikasi: %w", err)
	}
	return total, nil
}
