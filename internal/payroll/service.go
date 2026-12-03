package payroll

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"payrool/internal/attendance"
	"payrool/internal/eligibility"
	"payrool/internal/student"
)

type Service struct {
	repo           *Repository
	attendanceRepo *attendance.Repository
	studentRepo    *student.Repository
}

func NewService(repo *Repository, attendanceRepo *attendance.Repository, studentRepo *student.Repository) *Service {
	return &Service{repo: repo, attendanceRepo: attendanceRepo, studentRepo: studentRepo}
}

func (s *Service) CalculatePayroll(studentID int, periodStart, periodEnd string) (Payroll, error) {
	if err := validateCalculationInputs(studentID, periodStart, periodEnd); err != nil {
		return Payroll{}, err
	}

	if _, err := s.repo.GetByStudentAndPeriod(studentID, periodStart, periodEnd); err == nil {
		return Payroll{}, errors.New("payroll already exists for this student and period")
	}

	payroll, err := s.buildPayroll(studentID, periodStart, periodEnd)
	if err != nil {
		return Payroll{}, err
	}

	id, err := s.repo.Create(payroll)
	if err != nil {
		return Payroll{}, err
	}
	payroll.ID = int(id)
	return payroll, nil
}

// RecalculatePayroll refreshes a pending payroll entry after attendance updates.
func (s *Service) RecalculatePayroll(studentID int, periodStart, periodEnd string) (Payroll, error) {
	if err := validateCalculationInputs(studentID, periodStart, periodEnd); err != nil {
		return Payroll{}, err
	}

	existing, err := s.repo.GetByStudentAndPeriod(studentID, periodStart, periodEnd)
	if err == nil {
		if existing.PaymentStatus != "pending" {
			return Payroll{}, fmt.Errorf("cannot recalculate payroll with status %q", existing.PaymentStatus)
		}
		if err := s.repo.Delete(existing.ID); err != nil {
			return Payroll{}, fmt.Errorf("failed to replace existing payroll: %w", err)
		}
	}

	payroll, err := s.buildPayroll(studentID, periodStart, periodEnd)
	if err != nil {
		return Payroll{}, err
	}

	id, err := s.repo.Create(payroll)
	if err != nil {
		return Payroll{}, err
	}
	payroll.ID = int(id)
	return payroll, nil
}

func (s *Service) buildPayroll(studentID int, periodStart, periodEnd string) (Payroll, error) {
	st, err := s.studentRepo.GetByID(studentID)
	if err != nil {
		return Payroll{}, fmt.Errorf("student not found: %w", err)
	}

	attendanceList, err := s.attendanceRepo.ListByStudent(studentID)
	if err != nil {
		return Payroll{}, fmt.Errorf("failed to retrieve attendance: %w", err)
	}

	expectedDays := countExpectedDays(periodStart, periodEnd)
	presentDays := 0
	for _, record := range attendanceList {
		if isWithinPeriod(record.AttendanceDate, periodStart, periodEnd) {
			if strings.EqualFold(record.Status, "present") || strings.EqualFold(record.Status, "late") || strings.EqualFold(record.Status, "excused") {
				presentDays++
			}
		}
	}

	attendancePercentage := 0.0
	if expectedDays > 0 {
		attendancePercentage = (float64(presentDays) / float64(expectedDays)) * 100
	}

	eligible := eligibility.IsEligible(attendancePercentage)
	payableDays := 0
	grossAmount := 0.0
	if eligible {
		payableDays = presentDays
		grossAmount = float64(payableDays) * st.DailyRate
	}

	now := time.Now().UTC().Format(time.RFC3339)
	return Payroll{
		StudentID:            studentID,
		PeriodStart:          periodStart,
		PeriodEnd:            periodEnd,
		ExpectedDays:         expectedDays,
		PresentDays:          presentDays,
		AttendancePercentage: attendancePercentage,
		Eligible:             eligible,
		DailyRate:            st.DailyRate,
		PayableDays:          payableDays,
		GrossAmount:          grossAmount,
		PaymentStatus:        "pending",
		ProcessedAt:          "",
		CreatedAt:            now,
		UpdatedAt:            now,
	}, nil
}

func validateCalculationInputs(studentID int, periodStart, periodEnd string) error {
	if studentID <= 0 {
		return errors.New("invalid student ID")
	}
	return validateDateRange(periodStart, periodEnd)
}

func (s *Service) GetPayroll(id int) (Payroll, error) {
	if id <= 0 {
		return Payroll{}, errors.New("invalid payroll ID")
	}
	return s.repo.GetByID(id)
}

func (s *Service) ListPayroll() ([]Payroll, error) {
	return s.repo.List()
}

func (s *Service) ListPayrollByStudent(studentID int) ([]Payroll, error) {
	if studentID <= 0 {
		return nil, errors.New("invalid student ID")
	}
	return s.repo.ListByStudent(studentID)
}

func (s *Service) UpdateStatus(id int, status string) error {
	if id <= 0 {
		return errors.New("invalid payroll ID")
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		return errors.New("payment status is required")
	}

	validTransitions := map[string]map[string]bool{
		"pending": {
			"approved": true,
			"rejected": true,
		},
		"approved": {
			"paid":     true,
			"rejected": true,
		},
	}

	existing, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("payroll not found: %w", err)
	}

	if !validTransitions[existing.PaymentStatus][status] {
		return fmt.Errorf("invalid status transition from %q to %q", existing.PaymentStatus, status)
	}

	return s.repo.UpdateStatus(id, status)
}

func validateDateRange(periodStart, periodEnd string) error {
	if strings.TrimSpace(periodStart) == "" || strings.TrimSpace(periodEnd) == "" {
		return errors.New("period start and end dates are required")
	}

	start, err := time.Parse("2006-01-02", periodStart)
	if err != nil {
		return errors.New("period start must be in YYYY-MM-DD format")
	}
	end, err := time.Parse("2006-01-02", periodEnd)
	if err != nil {
		return errors.New("period end must be in YYYY-MM-DD format")
	}
	if end.Before(start) {
		return errors.New("period end must be on or after period start")
	}
	return nil
}

func countExpectedDays(periodStart, periodEnd string) int {
	start, err := time.Parse("2006-01-02", periodStart)
	if err != nil {
		return 0
	}
	end, err := time.Parse("2006-01-02", periodEnd)
	if err != nil {
		return 0
	}

	return int(end.Sub(start).Hours()/24) + 1
}

func isWithinPeriod(dateText, periodStart, periodEnd string) bool {
	date, err := time.Parse("2006-01-02", dateText)
	if err != nil {
		return false
	}
	start, err := time.Parse("2006-01-02", periodStart)
	if err != nil {
		return false
	}
	end, err := time.Parse("2006-01-02", periodEnd)
	if err != nil {
		return false
	}
	return !date.Before(start) && !date.After(end)
}
