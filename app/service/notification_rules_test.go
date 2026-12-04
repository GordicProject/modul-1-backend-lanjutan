package service

import (
	"errors"
	"strings"
	"testing"

	"api-students/app/model"
)

func TestBuildMessage(t *testing.T) {
	user := model.User{ID: 7, Username: "mhsuji", Email: "mhsuji@student.unair.ac.id"}
	event := model.EnrollmentEvent{
		UserID: 7, CourseID: 4, CourseCode: "IF302", CourseName: "Keamanan Informasi",
		FromCourseCode: "IF102", FromCourseName: "Basis Data Lanjut",
	}
	tests := []struct {
		eventType   string
		wantSubject string
	}{
		{model.EventEnrollmentCreated, "KRS: berhasil terdaftar di IF302 Keamanan Informasi"},
		{model.EventEnrollmentDropped, "KRS: keluar dari IF302 Keamanan Informasi"},
		{model.EventEnrollmentSwapped, "KRS: pindah dari IF102 Basis Data Lanjut ke IF302 Keamanan Informasi"},
	}
	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			msg, err := BuildMessage(tt.eventType, event, user)
			if err != nil {
				t.Fatalf("error tidak diharapkan: %v", err)
			}
			if msg.Subject != tt.wantSubject {
				t.Errorf("subject = %q, seharusnya %q", msg.Subject, tt.wantSubject)
			}
			if msg.To != user.Email {
				t.Errorf("to = %q, seharusnya %q", msg.To, user.Email)
			}
			if !strings.Contains(msg.Body, user.Username) {
				t.Errorf("body tidak menyebut username: %q", msg.Body)
			}
		})
	}

	t.Run("event tidak dikenal", func(t *testing.T) {
		_, err := BuildMessage("enrollment.unknown", event, user)
		if !errors.Is(err, errUnknownEvent) {
			t.Errorf("error = %v, seharusnya membungkus errUnknownEvent", err)
		}
	})
}

// BuildQuotaMessage adalah fungsi murni: dari event kuota dan user,
// bangun pesan siap kirim. Kuota naik >= turun -> pesan berbeda.
// Signature sengaja memakai nilai testing.T, bukan pointer.
func TestBuildQuotaMessage(t *testing.T) {
	user := model.User{ID: 8, Username: "budi", Email: "budi@student.unair.ac.id"}
	quotaUp := model.QuotaEvent{
		UserID: 8, CourseID: 4, CourseCode: "IF302", CourseName: "Keamanan Informasi",
		OldQuota: 40, NewQuota: 50,
	}
	quotaDown := model.QuotaEvent{
		UserID: 8, CourseID: 4, CourseCode: "IF302", CourseName: "Keamanan Informasi",
		OldQuota: 50, NewQuota: 40,
	}

	t.Run("kuota naik", func(t *testing.T) {
		msg := BuildQuotaMessage(quotaUp, user)
		if msg.Subject != "KRS: kuota IF302 dinaikkan" {
			t.Errorf("subject = %q, seharusnya dinaikkan", msg.Subject)
		}
		if msg.To != user.Email {
			t.Errorf("to = %q, seharusnya %q", msg.To, user.Email)
		}
	})

	t.Run("kuota turun", func(t *testing.T) {
		msg := BuildQuotaMessage(quotaDown, user)
		if msg.Subject != "KRS: kuota IF302 diturunkan" {
			t.Errorf("subject = %q, seharusnya diturunkan", msg.Subject)
		}
		if !strings.Contains(msg.Body, "40") {
			t.Errorf("body tidak menyebut kuota baru 40: %q", msg.Body)
		}
	})
}
