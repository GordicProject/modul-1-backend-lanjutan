package model

import "time"

// Supervisor adalah profil kuota pembimbing tugas akhir.
// SupervisedCount harus selalu sama dengan jumlah baris supervisions
// milik supervisor ini — CHECK constraint di database adalah jaring
// pengaman terakhir.
type Supervisor struct {
	ID             int       `json:"id"`
	UserID         int       `json:"user_id"`
	Quota          int       `json:"quota"`
	SupervisedCount int      `json:"supervised_count"`
	Version        int       `json:"version"`
	CreatedAt      time.Time `json:"created_at"`
}

// Supervision adalah relasi antara satu supervisor dan satu mahasiswa.
type Supervision struct {
	ID           int       `json:"id"`
	SupervisorID int       `json:"supervisor_id"`
	UserID       int       `json:"user_id"`
	AssignedAt   time.Time `json:"assigned_at"`
}

// AssignRequest: admin menunjuk satu mahasiswa ke satu supervisor.
type AssignRequest struct {
	StudentUserID int `json:"student_user_id" validate:"min=1"`
}

// SwitchRequest: mahasiswa pindah dari satu supervisor ke supervisor lain.
// from_supervisor_id dan to_supervisor_id harus berbeda (divalidasi di
// service); student_user_id adalah mahasiswa yang pindah.
type SwitchRequest struct {
	FromSupervisorID int `json:"from_supervisor_id" validate:"min=1"`
	ToSupervisorID   int `json:"to_supervisor_id" validate:"min=1"`
	StudentUserID    int `json:"student_user_id" validate:"min=1"`
}

// UpdateSupervisorQuotaRequest: patch kuota memakai version.
// Optimistic locking: bila version sudah berubah sejak client melihatnya,
// UPDATE mengenai nol baris dan aplikasi menjawab 409 VERSION_CONFLICT.
type UpdateSupervisorQuotaRequest struct {
	Quota   int `json:"quota" validate:"min=1,max=50"`
	Version int `json:"version" validate:"min=1"`
}
