package service_test

import (
	"errors"
	"fmt"
	"testing"

	"api-students/app/repository"
	"api-students/app/service"
	"api-students/helper"
)

// Test ini memastikan setiap
// error dari repository berubah menjadi response yang tepat — termasuk
// error yang sudah dibungkus dengan fmt.Errorf("...: %w", err).
func TestTranslateCourseError(t *testing.T) {
	tests := []struct {
		err        error
		wantStatus int
		wantCode   string
	}{
		{repository.ErrNotFound, 404, helper.CodeNotFound},
		{repository.ErrCourseFull, 409, "COURSE_FULL"},
		{repository.ErrDuplicate, 409, "ALREADY_ENROLLED"},
		{repository.ErrNotEnrolled, 409, "NOT_ENROLLED"},
		{repository.ErrVersionConflict, 409, "VERSION_CONFLICT"},
		{repository.ErrQuotaBelowFilled, 409, "QUOTA_BELOW_ENROLLED"},
		{fmt.Errorf("lapisan luar: %w", repository.ErrCourseFull), 409, "COURSE_FULL"},
		{errors.New("koneksi PostgreSQL putus"), 500, helper.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			var appErr *helper.AppError
			if !errors.As(service.translateCourseError(tt.err), &appErr) {
				t.Fatalf("hasil bukan *helper.AppError")
			}
			if appErr.Status != tt.wantStatus || appErr.Code != tt.wantCode {
				t.Errorf("dapat %d %s, seharusnya %d %s", appErr.Status, appErr.Code, tt.wantStatus, tt.wantCode)
			}
		})
	}
}
