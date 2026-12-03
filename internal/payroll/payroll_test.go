package payroll

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"payrool/internal/attendance"
	"payrool/internal/student"

	_ "modernc.org/sqlite"
)

func setupPayrollTestDB(t *testing.T) (*sql.DB, *student.Repository, *attendance.Repository) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	if _, err = db.Exec(`
		CREATE TABLE students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_no TEXT NOT NULL UNIQUE,
			full_name TEXT NOT NULL,
			email TEXT,
			phone TEXT,
			program TEXT,
			daily_rate REAL NOT NULL,
			active INTEGER NOT NULL DEFAULT 1
		);
		CREATE TABLE attendance (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			attendance_date TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(student_id, attendance_date)
		);
		CREATE TABLE payroll (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			period_start TEXT NOT NULL,
			period_end TEXT NOT NULL,
			expected_days INTEGER NOT NULL,
			present_days INTEGER NOT NULL,
			attendance_percentage REAL NOT NULL,
			eligible INTEGER NOT NULL,
			daily_rate REAL NOT NULL,
			payable_days INTEGER NOT NULL,
			gross_amount REAL NOT NULL,
			payment_status TEXT NOT NULL DEFAULT 'pending',
			processed_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(student_id, period_start, period_end)
		);
	`); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}

	t.Cleanup(func() { db.Close() })
	return db, student.NewRepository(db), attendance.NewRepository(db)
}

func seedAttendanceDays(t *testing.T, repo *attendance.Repository, studentID int, totalDays, presentDays int) {
	t.Helper()
	for day := 1; day <= totalDays; day++ {
		status := "absent"
		if day <= presentDays {
			status = "present"
		}
		date := fmt.Sprintf("2026-10-%02d", day)
		_, err := repo.Create(attendance.Attendance{
			StudentID:      studentID,
			AttendanceDate: date,
			Status:         status,
			CreatedAt:      "2026-10-01T00:00:00Z",
			UpdatedAt:      "2026-10-01T00:00:00Z",
		})
		if err != nil {
			t.Fatalf("failed to seed attendance for %s: %v", date, err)
		}
	}
}

func TestPayrollEligibleStudent(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)

	studentID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY001",
		FullName:  "Ada Doe",
		DailyRate: 7500,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}

	seedAttendanceDays(t, attendanceRepo, int(studentID), 20, 20)

	payroll, err := service.CalculatePayroll(int(studentID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("failed to calculate payroll: %v", err)
	}

	if !payroll.Eligible {
		t.Fatal("expected student to be eligible")
	}
	if payroll.ExpectedDays != 20 {
		t.Fatalf("expected 20 expected days, got %d", payroll.ExpectedDays)
	}
	if payroll.GrossAmount != 150000 {
		t.Fatalf("expected amount 150000, got %.2f", payroll.GrossAmount)
	}
}

func TestPayrollBelowThresholdStudent(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)

	studentID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY002",
		FullName:  "Grace Doe",
		DailyRate: 7500,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}

	// 12/20 days present = 60%, below the 70% threshold.
	seedAttendanceDays(t, attendanceRepo, int(studentID), 20, 12)

	payroll, err := service.CalculatePayroll(int(studentID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("failed to calculate payroll: %v", err)
	}

	if payroll.Eligible {
		t.Fatal("expected student to be ineligible")
	}
	if payroll.GrossAmount != 0 {
		t.Fatalf("expected zero payment, got %.2f", payroll.GrossAmount)
	}
}

func TestPayrollExactThresholdBoundary(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)

	eligibleID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY003",
		FullName:  "Boundary Pass",
		DailyRate: 5000,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}
	// 14/20 = 70.0% -> eligible.
	seedAttendanceDays(t, attendanceRepo, int(eligibleID), 20, 14)

	pPass, err := service.CalculatePayroll(int(eligibleID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("calculate failed: %v", err)
	}
	if !pPass.Eligible || pPass.GrossAmount != 70000 {
		t.Fatalf("expected eligible with 70000 gross, got eligible=%v gross=%.2f", pPass.Eligible, pPass.GrossAmount)
	}

	ineligibleID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY004",
		FullName:  "Boundary Fail",
		DailyRate: 5000,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}
	// 13/20 = 65.0% -> ineligible.
	seedAttendanceDays(t, attendanceRepo, int(ineligibleID), 20, 13)

	pFail, err := service.CalculatePayroll(int(ineligibleID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("calculate failed: %v", err)
	}
	if pFail.Eligible || pFail.GrossAmount != 0 {
		t.Fatalf("expected ineligible with 0 gross, got eligible=%v gross=%.2f", pFail.Eligible, pFail.GrossAmount)
	}
}

func TestPayrollRecalculateAfterAttendanceUpdate(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)

	studentID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY005",
		FullName:  "Recalc Student",
		DailyRate: 6000,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}

	// Start with 13/20 present (65% -> ineligible).
	seedAttendanceDays(t, attendanceRepo, int(studentID), 20, 13)

	initial, err := service.CalculatePayroll(int(studentID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("initial calculate failed: %v", err)
	}
	if initial.Eligible || initial.GrossAmount != 0 {
		t.Fatalf("expected initial payroll to be ineligible, got %+v", initial)
	}

	// Correct 2 absent days to present -> 15/20 (75% -> eligible).
	for _, date := range []string{"2026-10-14", "2026-10-15"} {
		rec, err := attendanceRepo.GetByStudentAndDate(int(studentID), date)
		if err != nil {
			t.Fatalf("failed to fetch attendance %s: %v", date, err)
		}
		rec.Status = "present"
		rec.UpdatedAt = "2026-10-21T00:00:00Z"
		if err := attendanceRepo.Update(rec); err != nil {
			t.Fatalf("failed to update attendance %s: %v", date, err)
		}
	}

	recalculated, err := service.RecalculatePayroll(int(studentID), "2026-10-01", "2026-10-20")
	if err != nil {
		t.Fatalf("recalculate failed: %v", err)
	}
	if !recalculated.Eligible || recalculated.PresentDays != 15 || recalculated.GrossAmount != 90000 {
		t.Fatalf("unexpected recalculated payroll: %+v", recalculated)
	}

	// Once approved, recalculation must be rejected.
	if err := service.UpdateStatus(recalculated.ID, "approved"); err != nil {
		t.Fatalf("approve failed: %v", err)
	}
	if _, err := service.RecalculatePayroll(int(studentID), "2026-10-01", "2026-10-20"); err == nil {
		t.Fatal("expected recalculation of approved payroll to fail")
	}
}

func TestPayrollApprovalStateTransitions(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)

	studentID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY006",
		FullName:  "Workflow Student",
		DailyRate: 4000,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}
	seedAttendanceDays(t, attendanceRepo, int(studentID), 10, 10)

	p, err := service.CalculatePayroll(int(studentID), "2026-10-01", "2026-10-10")
	if err != nil {
		t.Fatalf("calculate failed: %v", err)
	}

	// Cannot jump directly from pending -> paid.
	if err := service.UpdateStatus(p.ID, "paid"); err == nil {
		t.Fatal("expected pending -> paid transition to be rejected")
	}

	// Valid lifecycle: pending -> approved -> paid.
	if err := service.UpdateStatus(p.ID, "approved"); err != nil {
		t.Fatalf("expected pending -> approved to succeed: %v", err)
	}
	if err := service.UpdateStatus(p.ID, "paid"); err != nil {
		t.Fatalf("expected approved -> paid to succeed: %v", err)
	}

	// Paid payroll cannot move back to approved.
	if err := service.UpdateStatus(p.ID, "approved"); err == nil {
		t.Fatal("expected paid -> approved transition to be rejected")
	}

	finalRecord, err := service.GetPayroll(p.ID)
	if err != nil {
		t.Fatalf("failed to fetch final payroll: %v", err)
	}
	if finalRecord.PaymentStatus != "paid" {
		t.Fatalf("expected status paid, got %q", finalRecord.PaymentStatus)
	}
}

func TestHandlerPayrollLifecycle(t *testing.T) {
	db, studentRepo, attendanceRepo := setupPayrollTestDB(t)
	repo := NewRepository(db)
	service := NewService(repo, attendanceRepo, studentRepo)
	handler := NewHandler(service)

	studentID, err := studentRepo.Create(student.Student{
		StudentNo: "PAY007",
		FullName:  "HTTP Integration",
		DailyRate: 5000,
		Active:    true,
	})
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}
	seedAttendanceDays(t, attendanceRepo, int(studentID), 10, 8)

	// 1. POST /api/payroll/calculate
	body, _ := json.Marshal(calculatePayrollRequest{
		StudentID:   int(studentID),
		PeriodStart: "2026-10-01",
		PeriodEnd:   "2026-10-10",
	})
	calcReq := httptest.NewRequest(http.MethodPost, "/api/payroll/calculate", bytes.NewReader(body))
	calcRec := httptest.NewRecorder()
	handler.CalculatePayroll(calcRec, calcReq)
	if calcRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", calcRec.Code, calcRec.Body.String())
	}

	var calcResp calculatePayrollResponse
	if err := json.NewDecoder(calcRec.Body).Decode(&calcResp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	// 2. Direct pay before approval fails with 400
	earlyPayReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/payroll/%d/pay", calcResp.ID), nil)
	earlyPayRec := httptest.NewRecorder()
	handler.MarkPayrollPaid(earlyPayRec, earlyPayReq)
	if earlyPayRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for premature pay, got %d", earlyPayRec.Code)
	}

	// 3. Approve then pay succeeds
	appReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/payroll/%d/approve", calcResp.ID), nil)
	appRec := httptest.NewRecorder()
	handler.ApprovePayroll(appRec, appReq)
	if appRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on approve, got %d", appRec.Code)
	}

	payReq := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/payroll/%d/pay", calcResp.ID), nil)
	payRec := httptest.NewRecorder()
	handler.MarkPayrollPaid(payRec, payReq)
	if payRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on pay, got %d", payRec.Code)
	}
}
