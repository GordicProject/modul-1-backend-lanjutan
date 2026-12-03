package helper

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"api-students/app/model"
)

var (
	// ErrTemporaryDelivery: server email sibuk / jaringan putus. Retry kemungkinan berhasil.
	ErrTemporaryDelivery = errors.New("pengiriman gagal sementara")
	// ErrPermanentDelivery: alamat tujuan tidak ada. Retry seribu kali hasilnya sama.
	ErrPermanentDelivery = errors.New("pengiriman gagal permanen")
)

// Mailer adalah kemampuan mengirim pesan. Service hanya mengenal interface ini.
type Mailer interface {
	Send(ctx context.Context, msg model.Message) error
}

// LogMailer: mailer tiruan; menulis ke logs/mail.log, lambat, dan sesekali gagal.
type LogMailer struct {
	mu        sync.Mutex
	path      string
	delay     time.Duration
	failEvery int64
	attempts  atomic.Int64
}

// NewLogMailer: delay = lama satu pengiriman; failEvery = setiap attempt
// ke-N gagal sementara (0 = tidak pernah).
func NewLogMailer(path string, delay time.Duration, failEvery int) (Mailer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("menyiapkan folder log email: %w", err)
	}
	// Pointer, bukan nilai: mutex dan counter harus dimiliki bersama oleh
	// seluruh goroutine worker, bukan disalin per pemanggilan.
	return &LogMailer{path: path, delay: delay, failEvery: int64(failEvery)}, nil
}

func (m *LogMailer) Send(ctx context.Context, msg model.Message) error {
	n := m.attempts.Add(1)

	// Meniru waktu tempuh. Bila context dibatalkan lebih dulu, berhenti saat itu juga.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(m.delay):
	}

	// Domain .invalid dicadangkan RFC 2606; dijamin tidak pernah ada.
	if strings.HasSuffix(strings.ToLower(msg.To), ".invalid") {
		return fmt.Errorf("%w: alamat %s tidak ditemukan", ErrPermanentDelivery, msg.To)
	}
	if m.failEvery > 0 && n%m.failEvery == 0 {
		return fmt.Errorf("%w: server email sibuk (attempt ke-%d)", ErrTemporaryDelivery, n)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	f, err := os.OpenFile(m.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTemporaryDelivery, err)
	}
	defer f.Close()

	// Hanya alamat dan subjek yang dicatat (isi pesan bisa memuat data pribadi).
	_, err = fmt.Fprintf(f, "%s to=%s subject=%q\n",
		time.Now().Format(time.RFC3339), msg.To, msg.Subject)
	return err
}
