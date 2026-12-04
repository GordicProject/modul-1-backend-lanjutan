package service_test

import (
	"context"
	"sync"

	"api-students/app/model"
	"api-students/app/repository"
)

// Pastikan di waktu compile bahwa fake memenuhi interface yang ditiru.
// Bila suatu hari interface berubah, baris ini yang pertama kali gagal,
// bukan test yang memakainya.
var _ repository.CourseRepository = (*fakeCourseRepo)(nil)

// fakeCourseRepo menggantikan repository kelas Postgres di memory.
// Mutex diperlukan karena Fiber melayani request di goroutine yang berbeda.
type fakeCourseRepo struct {
	repository.CourseRepository // method lain: panic bila terpanggil
	mu                          sync.Mutex
	courses                     map[int]model.Course
	enrolled                    map[[2]int]bool // {courseID, userID}
	takenCredits               map[int]int      // userID -> SKS yang sudah diambil
	credits                     map[int]int      // courseID -> SKS kelas
}

// newFakeCourseRepo membuat fake KOSONG dan bebas mutex: seluruh state
// awal diisi lewat parameter oleh test pemakai.
func newFakeCourseRepo(courses []model.Course, enrolled map[[2]int]bool,
	taken map[int]int, creditsByCourse map[int]int) *fakeCourseRepo {
	m := map[int]model.Course{}
	for _, c := range courses {
		m[c.ID] = c
	}
	return &fakeCourseRepo{
		courses: m,
		enrolled: enrolled,
		takenCredits: func() map[int]int {
			if taken == nil {
				taken = map[int]int{}
			}
			return taken
		}(),
		credits: func() map[int]int {
			if creditsByCourse == nil {
				creditsByCourse = map[int]int{}
			}
			return creditsByCourse
		}(),
	}
}

func (f *fakeCourseRepo) WithTx(_ repository.DBTX) repository.CourseRepository {
	return f
}

func (f *fakeCourseRepo) FindByID(_ context.Context, id int) (model.Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[id]
	if !ok {
		return model.Course{}, repository.ErrNotFound
	}
	return c, nil
}

func (f *fakeCourseRepo) SumCredits(_ context.Context, userID int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.takenCredits[userID], nil
}

func (f *fakeCourseRepo) IncrementEnrolled(_ context.Context, courseID int) (model.Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[courseID]
	if !ok {
		return model.Course{}, repository.ErrNotFound
	}
	if c.EnrolledCount >= c.Quota {
		return model.Course{}, repository.ErrCourseFull
	}
	c.EnrolledCount++
	c.Version++
	f.courses[courseID] = c
	return c, nil
}

func (f *fakeCourseRepo) DecrementEnrolled(_ context.Context, courseID int) (model.Course, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.courses[courseID]
	if !ok {
		return model.Course{}, repository.ErrNotFound
	}
	c.EnrolledCount--
	c.Version++
	f.courses[courseID] = c
	return c, nil
}

func (f *fakeCourseRepo) DeleteEnrollment(_ context.Context, courseID, userID int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := [2]int{courseID, userID}
	if !f.enrolled[key] {
		return repository.ErrNotEnrolled
	}
	delete(f.enrolled, key)
	return nil
}

func (f *fakeCourseRepo) LockStudent(_ context.Context, _ int) error { return nil }

func (f *fakeCourseRepo) LockCourses(_ context.Context, _ ...int) error { return nil }

// insertEnrollment memaksa satu kunci per pasangan (courseID, userID).
func (f *fakeCourseRepo) InsertEnrollment(_ context.Context, courseID, userID int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := [2]int{courseID, userID}
	if f.enrolled[key] {
		return repository.ErrDuplicate
	}
	f.enrolled[key] = true
	return nil
}

// fakeOutbox mencatat event KRS untuk test. CourseService.*** hanya
// memanggil WithTx dan Insert; method lain (FetchUnpublished, dll.)
// berasal dari interface yang di-embed dan tidak akan terpanggil.
type fakeOutbox struct {
	repository.OutboxRepository
	mu      sync.Mutex
	events  []string
	nextID  int64
}

func newFakeOutbox() *fakeOutbox {
	return &fakeOutbox{nextID: 1}
}

func (f *fakeOutbox) WithTx(_ repository.DBTX) repository.OutboxRepository {
	return f
}

func (f *fakeOutbox) Insert(_ context.Context, eventType string, _ any) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, eventType)
	id := f.nextID
	f.nextID++
	return id, nil
}
