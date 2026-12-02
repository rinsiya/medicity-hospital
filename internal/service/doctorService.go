package service

import (
	"context"
	"errors"
	"fmt"
	"medicity/database"
	"medicity/internal/dto"
	"medicity/internal/models"
	"medicity/internal/repository"
	"medicity/logger"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DoctorService interface {
	GetDoctorByID(doctorID uint) *models.Doctor

	GetDoctorByUserID(userID uint) *models.Doctor
	UpdateDoctorStatus(userID uint, status models.VerificationStatus) error

	GetDoctorProfile(userID uint) (*dto.DoctorProfileResponse, error)
	AddProfessionalExperience(doctorID uint, userID uint, jobTitle string, period string, hospital string) error
	//GetProfileToSubmit(userID uint,doctorID uint) (*dto.DoctorProfileToSubmit, error)

	CompleteProfile1(input *dto.DoctorCompleteProfile1, DoctorID uint) error
	GetDoctorExperience(doctorID uint) ([]models.ProfessionalExperience, error)
	DeleteExperience(experienceID string) error
	UpdateDoctorProfile(input *dto.DoctorUpdateProfile, DoctorID uint, userID uint) error
	GetDashboardData(doctorID uint) (repository.DoctorDashboardStats, error)
	GetWalletDashboard(doctorID uint,
		now time.Time,
		location *time.Location,
	) (repository.WalletDashboard, error)
	GetAppointmentDetailsByID(
		ctx context.Context,
		appointmentID int64,
	) (*models.Appointment, *models.Patient, error)
	CreateTimeSlot(doctorID uint, date string, from string, to string) (*models.DoctorTimeSlot, error)
	GetUpcomingTimeSlots(doctorID uint) ([]models.DoctorTimeSlot, error)
}

type doctorService struct {
	doctorRepo      repository.DoctorRepository
	userRepo        repository.UserRepository
	appointmentRepo repository.AppointmentRepository
	departmentRepo  repository.DepartmentRepository
}

func NewDoctorService(doctorRepo repository.DoctorRepository, userRepo repository.UserRepository, departmentRepo repository.DepartmentRepository,
	appointmentRepo repository.AppointmentRepository,
) DoctorService {
	return &doctorService{
		doctorRepo:      doctorRepo,
		userRepo:        userRepo,
		departmentRepo:  departmentRepo,
		appointmentRepo: appointmentRepo,
	}
}

func (s *doctorService) GetUpcomingTimeSlots(doctorID uint) ([]models.DoctorTimeSlot, error) {
	if doctorID == 0 {
		return nil, errors.New("invalid doctor ID")
	}

	return s.doctorRepo.GetUpcomingTimeSlots(doctorID)
}

func (s *doctorService) GetAppointmentDetailsByID(
	ctx context.Context,
	appointmentID int64,
) (*models.Appointment, *models.Patient, error) {
	return s.doctorRepo.GetAppointmentDetailsByID(ctx, appointmentID)
}
func (s *doctorService) GetWalletDashboard(
	doctorID uint,
	now time.Time,
	location *time.Location,
) (repository.WalletDashboard, error) {
	return s.doctorRepo.GetWalletDashboard(doctorID, now, location)
}

func (s *doctorService) CreateTimeSlot(doctorID uint, dateInput string,
	startInput string, endInput string) (*models.DoctorTimeSlot, error) {
	if doctorID == 0 {
		return nil, errors.New("doctor ID is required")
	}

	date, err := time.Parse("2006-01-02", dateInput)
	if err != nil {
		return nil, fmt.Errorf("invalid date: expected YYYY-MM-DD: %w", err)
	}

	startTime, err := time.Parse("15:04", startInput)
	if err != nil {
		return nil, fmt.Errorf("invalid start time: expected HH:MM: %w", err)
	}

	endTime, err := time.Parse("15:04", endInput)
	if err != nil {
		return nil, fmt.Errorf("invalid end time: expected HH:MM: %w", err)
	}

	if !startTime.Before(endTime) {
		return nil, errors.New("start time must be earlier than end time")
	}

	slot := &models.DoctorTimeSlot{
		DoctorID:  doctorID,
		Date:      date,
		StartTime: startTime,
		EndTime:   endTime,
		Status:    models.SlotAvailable,
	}

	logger.Log.Info(
		"saving time slot",
		zap.Uint("doctor_id", slot.DoctorID),
		zap.Time("date", slot.Date),
		zap.Time("start_time", slot.StartTime),
		zap.Time("end_time", slot.EndTime),
		zap.String("status", string(slot.Status)),
	)
	if err := s.doctorRepo.CreateTimeSlot(slot); err != nil {
		return nil, fmt.Errorf("save time slot: %w", err)
	}

	return slot, nil
}

func (s *doctorService) GetDashboardData(doctorID uint) (repository.DoctorDashboardStats, error) {
	return s.appointmentRepo.GetDashboardStats(doctorID, time.Now(), time.Local) // Use the app's configured timezone.

}

func (s *doctorService) DeleteExperience(experienceID string) error {
	return s.doctorRepo.DeleteExperience(experienceID)
}

func (s *doctorService) GetDoctorExperience(doctorID uint) ([]models.ProfessionalExperience, error) {
	return s.doctorRepo.GetDoctorExperience(doctorID)
}

func (s *doctorService) GetDoctorByID(doctorID uint) *models.Doctor {
	doctor, err := s.doctorRepo.GetDoctorByID(doctorID)

	if err != nil {
		return nil
	}

	return doctor
}

func (s *doctorService) GetDoctorByUserID(userID uint) *models.Doctor {
	doctor, err := s.doctorRepo.GetDoctorByUserID(userID)

	if err != nil {
		return nil
	}

	return doctor
}

func (s *doctorService) CompleteProfile1(input *dto.DoctorCompleteProfile1, DoctorID uint) error {

	return s.doctorRepo.CompleteProfile1(input, DoctorID)
}
func (s *doctorService) AddProfessionalExperience(doctorID uint, userID uint, jobTitle string, period string, hospital string) error {
	err := s.doctorRepo.AddProfessionalExperience(doctorID, jobTitle, period, hospital)
	if err != nil {
		return err
	}

	return nil
}
func (s *doctorService) UpdateDoctorStatus(userID uint, status models.VerificationStatus) error {
	return s.doctorRepo.UpdateDoctorStatus(userID, status)
}
func (s *doctorService) GetDoctorProfile(
	userID uint,
) (*dto.DoctorProfileResponse, error) {

	return s.doctorRepo.GetDoctorProfile(userID)
}

func (s *doctorService) UpdateDoctorProfile(input *dto.DoctorUpdateProfile, DoctorID uint, UserID uint) error {

	err := database.DB.Transaction(func(tx *gorm.DB) error {

		user := &models.User{
			UserID: UserID,
			Email:  input.Email,
			Phone:  input.Phone,
		}

		if err := s.userRepo.UpdateDoctor(tx, user); err != nil {
			logger.Log.Info("error",
				zap.Error(err),
			)
			return err
		}

		department, err := s.departmentRepo.GetDepartmentID(tx, input.DepartmentName)
		if err != nil {
			logger.Log.Info("error",
				zap.Error(err),
			)
			return err

		}
		doctor := &models.Doctor{
			DoctorID:         DoctorID,
			FirstName:        input.FirstName,
			LastName:         input.LastName,
			ProfessionalRole: input.ProfessionalRole,
			DepartmentID:     &department.DepartmentID,
			Experience:       input.Experience,
			HospitalAddress:  input.HospitalAddress,
		}

		if err := s.doctorRepo.UpdateDoctorProfile(tx, doctor); err != nil {
			logger.Log.Info("error",
				zap.Error(err),
			)
			return err
		}
		return nil
	})
	logger.Log.Info("error",
		zap.Error(err),
	)
	return err
}
