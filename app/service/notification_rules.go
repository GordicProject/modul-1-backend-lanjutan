package service

import (
	"errors"
	"fmt"

	"api-students/app/model"
)

var errUnknownEvent = errors.New("jenis event tidak dikenal")

// BuildMessage menyusun pesan dari sebuah event KRS. Fungsi murni (mudah diuji).
func BuildMessage(eventType string, e model.EnrollmentEvent, user model.User) (model.Message, error) {
	course := e.CourseCode + " " + e.CourseName
	var subject, body string

	switch eventType {
	case model.EventEnrollmentCreated:
		subject = "KRS: berhasil terdaftar di " + course
		body = fmt.Sprintf("Halo %s, Anda tercatat sebagai peserta kelas %s.", user.Username, course)
	case model.EventEnrollmentDropped:
		subject = "KRS: keluar dari " + course
		body = fmt.Sprintf("Halo %s, Anda sudah tidak terdaftar di kelas %s.", user.Username, course)
	case model.EventEnrollmentSwapped:
		from := e.FromCourseCode + " " + e.FromCourseName
		subject = "KRS: pindah dari " + from + " ke " + course
		body = fmt.Sprintf("Halo %s, Anda telah pindah dari kelas %s ke kelas %s.", user.Username, from, course)
	default:
		return model.Message{}, fmt.Errorf("%w: %q", errUnknownEvent, eventType)
	}
	return model.Message{To: user.Email, Subject: subject, Body: body}, nil
}

// BuildQuotaMessage menyusun pesan dari event "kuota kelas berubah". Dipakai
// NotificationWorker untuk event jenis EventCourseQuotaChanged.
//
// Kursi bertambah: pesan "kuota dinaikkan" (baik-baik saja, bisa daftar).
// Kursi berkurang: pesan "kuota diturunkan" (hati-hati, mungkin kelas penuh).
func BuildQuotaMessage(e model.QuotaEvent, user model.User) model.Message {
	course := e.CourseCode + " " + e.CourseName
	var subject, body string
	if e.NewQuota >= e.OldQuota {
		subject = "KRS: kuota " + e.CourseCode + " dinaikkan"
		body = fmt.Sprintf("Halo %s, kuota kelas %s naik dari %d menjadi %d. Sekarang lebih longgar untuk mendaftar.",
			user.Username, course, e.OldQuota, e.NewQuota)
	} else {
		subject = "KRS: kuota " + e.CourseCode + " diturunkan"
		body = fmt.Sprintf("Halo %s, kuota kelas %s turun dari %d menjadi %d. Pastikan Anda masih terdaftar bila ingin mengikuti kelas ini.",
			user.Username, course, e.OldQuota, e.NewQuota)
	}
	return model.Message{To: user.Email, Subject: subject, Body: body}
}
