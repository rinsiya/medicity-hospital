package repository

import (
	"context"
	"errors"
	"medicity/database"
	"medicity/internal/dto"
	"medicity/internal/models"
	"medicity/logger"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DoctorRepository interface {
	CreateDoctor(tx *gorm.DB, doctor *models.Doctor) error
	GetDoctorByID(doctorID uint) (*models.Doctor, error)
	GetDoctorByUserID(userID uint) (*models.Doctor, error)
	CompleteProfile1(input *dto.DoctorCompleteProfile1, DoctorID uint) error
	GetDoctorProfile(userID uint) (*dto.DoctorProfileResponse, error)
	UpdateDoctorStatus(userID uint, status models.VerificationStatus) error
	AddProfessionalExperience(doctorID uint, jobTitle string, period string, hospital string) error
	GetDoctorExperience(doctorID uint) ([]models.ProfessionalExperience, error)
	DeleteExperience(experienceID string) error
	UpdateDoctorProfile(tx *gorm.DB, doctor *models.Doctor) error
	GetWalletDashboard(
		doctorID uint,
		now time.Time,
		location *time.Location,
	) (WalletDashboard, error)
	GetAppointmentDetailsByID(
		ctx context.Context,
		appointmentID int64,
	) (*models.Appointment, *models.Patient, error)

	CreateTimeSlot(slot *models.DoctorTimeSlot) error
	GetUpcomingTimeSlots(doctorID uint) ([]models.DoctorTimeSlot, error)
}

type doctorRepository struct{}

func NewDoctorRepository() DoctorRepository {
	return &doctorRepository{}
}

type WalletDashboard struct {
	AvailableBalance          int                `json:"availableBalance"`
	TotalEarned               int                `json:"totalEarned"`
	CurrentMonthAppointments  int64              `json:"currentMonthAppointments"`
	PreviousMonthAppointments int64              `json:"previousMonthAppointments"`
	AppointmentGrowthPercent  *float64           `json:"appointmentGrowthPercent"`
	LastWithdrawal            *WithdrawalSummary `json:"lastWithdrawal,omitempty"`
}

type WithdrawalSummary struct {
	Amount int                     `json:"amount"`
	Status models.WithdrawalStatus `json:"status"`
}

func (r *doctorRepository) GetUpcomingTimeSlots(doctorID uint) ([]models.DoctorTimeSlot, error) {
	var slots []models.DoctorTimeSlot
	logger.Log.Info("fetching time slots")
	today := time.Now().Format("2006-01-02")

	err := database.DB.
		Where("doctor_id = ? AND date >= ?", doctorID, today).
		Order("date ASC, start_time ASC").
		Find(&slots).Error
	for _, s := range slots {
		logger.Log.Info(
			"generated slot",
			zap.String("start_time", s.StartTime.Format("15:04")),
			zap.String("end_time", s.EndTime.Format("15:04")),
		)
	}
	return slots, err

}

func (r *doctorRepository) CreateTimeSlot(slot *models.DoctorTimeSlot) error {
	if slot == nil {
		return errors.New("slot is nil")
	}
	if !slot.StartTime.Before(slot.EndTime) {
		return errors.New("start time must be before end time")
	}

	const slotDuration = 15*time.Minute

	count := int(slot.EndTime.Sub(slot.StartTime) / slotDuration)
	if count == 0 {
		return nil 
	}

	slots := make([]models.DoctorTimeSlot, 0, count)
	for i := 0; i < count; i++ {
		start := slot.StartTime.Add(time.Duration(i) * slotDuration)

		slots = append(slots, models.DoctorTimeSlot{
			DoctorID:  slot.DoctorID,
			Date:      slot.Date,
			StartTime: start,
			EndTime:   start.Add(slotDuration),
			Status:    models.SlotAvailable,
		})
	}

	for _, s := range slots {
		logger.Log.Info(
			"generated slot",
			zap.String("start_time", s.StartTime.Format("15:04")),
			zap.String("end_time", s.EndTime.Format("15:04")),
		)
	}
	// logger.Log.Info(
	// 	"saving time slot",
	// 	zap.Uint("doctor_id", slot.DoctorID),
	// 	zap.Time("date", slot.Date),
	// 	zap.Time("start_time", slot.StartTime),
	// 	zap.Time("end_time", slot.EndTime),
	// 	zap.String("status", string(slot.Status)),
	// )
	return database.DB.Create(&slots).Error
}

func (r *doctorRepository) GetAppointmentDetailsByID(
	ctx context.Context,
	appointmentID int64,
) (*models.Appointment, *models.Patient, error) {
	var appointment *models.Appointment
	var patient *models.Patient

	// err := database.DB.WithContext(ctx).
	// 	Preload("Patient").
	// 	First(&appointment, "appointment_id = ?", appointmentID).Error
	// if err != nil {
	// 	return nil, nil, err
	// }

	// return appointment, appointment.Patient, nil

	err := database.DB.WithContext(ctx).
		First(&appointment, "appointment_id = ?", appointmentID).Error
	if err != nil {
		return nil, nil, err
	}

	err = database.DB.WithContext(ctx).
		First(&patient, "appointment.patient_id = ?", patient.PatientID).Error
	if err != nil {
		return nil, nil, err
	}
	return appointment, patient, nil

}
func (r *doctorRepository) GetWalletDashboard(
	doctorID uint,
	now time.Time,
	location *time.Location,
) (WalletDashboard, error) {
	if location == nil {
		location = time.UTC
	}

	localNow := now.In(location)
	startCurrentMonth := time.Date(localNow.Year(), localNow.Month(), 1, 0, 0, 0, 0, location)
	startPreviousMonth := startCurrentMonth.AddDate(0, -1, 0)

	var result WalletDashboard

	// Read wallet fields. If no wallet exists yet, return zero balances.
	var wallet models.Wallet
	err := database.DB.
		Where("doctor_id = ?", doctorID).
		Take(&wallet).Error
	if err != nil && err.Error() != "record not found" {
		return WalletDashboard{}, err
	}
	result.AvailableBalance = wallet.AvailableBalance
	result.TotalEarned = wallet.TotalEarned

	type monthlyAppointmentCounts struct {
		Current  int64 `gorm:"column:current_month"`
		Previous int64 `gorm:"column:previous_month"`
	}

	var counts monthlyAppointmentCounts

	err = database.DB.Raw(`
	SELECT
		COUNT(CASE
			WHEN date_time >= ? AND date_time < ? THEN 1
		END) AS current_month,
		COUNT(CASE
			WHEN date_time >= ? AND date_time < ? THEN 1
		END) AS previous_month
	FROM appointments
	WHERE doctor_id = ?
	  AND status <> ?
	  AND date_time >= ?
	  AND date_time < ?
`,
		startCurrentMonth,
		localNow,
		startPreviousMonth,
		startCurrentMonth,
		doctorID,
		models.AppointmentCancelled,
		startPreviousMonth,
		localNow,
	).Scan(&counts).Error
	if err != nil {
		return WalletDashboard{}, err
	}

	result.CurrentMonthAppointments = counts.Current
	result.PreviousMonthAppointments = counts.Previous

	// Growth is undefined when the previous month had no appointments.
	if counts.Previous > 0 {
		growth := (float64(counts.Current-counts.Previous) /
			float64(counts.Previous)) * 100
		result.AppointmentGrowthPercent = &growth
	}
	var withdrawal models.Withdrawal
	err = database.DB.
		Where("doctor_id = ?", doctorID).
		Order("created_at DESC").
		Take(&withdrawal).Error
	if err == nil {
		result.LastWithdrawal = &WithdrawalSummary{
			Amount: withdrawal.Amount,
			Status: withdrawal.Status,
		}
	} else if err.Error() != "record not found" {
		return WalletDashboard{}, err
	}

	return result, nil
}

func (r *doctorRepository) DeleteExperience(experienceID string) error {
	return database.DB.Delete(&models.ProfessionalExperience{}, "experience_id = ?", experienceID).Error

}

func (r *doctorRepository) GetDoctorExperience(doctorID uint) ([]models.ProfessionalExperience, error) {
	var experience []models.ProfessionalExperience
	err := database.DB.
		Where(
			"doctor_id = ?",
			doctorID,
		).
		Find(&experience).Error

	if err != nil {
		return nil, err
	}

	return experience, nil
}

func (r *doctorRepository) CreateDoctor(tx *gorm.DB, doctor *models.Doctor) error {

	return tx.Create(doctor).Error

}

func (r *doctorRepository) UpdateDoctorStatus(userID uint, status models.VerificationStatus) error {

	return database.DB.Model(&models.Doctor{}).
		Where("user_id = ?", userID).
		Update("verification_status", status).
		Error
}

func (r *doctorRepository) GetDoctorByID(doctorID uint) (*models.Doctor, error) {
	var doctor *models.Doctor

	err := database.DB.
		Where("doctor_id = ?", doctorID).
		First(&doctor).Error

	if err != nil {
		return nil, err
	}
	return doctor, nil
}

func (r *doctorRepository) GetDoctorByUserID(userID uint) (*models.Doctor, error) {
	var doctor *models.Doctor

	err := database.DB.
		Where("user_id = ?", userID).
		First(&doctor).Error

	if err != nil {
		return nil, err
	}

	return doctor, nil
}

func (r *doctorRepository) CompleteProfile1(input *dto.DoctorCompleteProfile1, DoctorID uint) error {

	return database.DB.Model(&models.Doctor{}).
		Where("doctor_id = ?", DoctorID).
		Updates(map[string]interface{}{
			"department_id":       input.DepartmentID,
			"professional_role":   input.ProfessionalRole,
			"HospitalAddress":     input.HospitalAddress,
			"Experience":          input.Experience,
			"verification_status": "completeLevel1",
		}).Error

}

func (r *doctorRepository) GetDoctorProfile(userID uint) (*dto.DoctorProfileResponse, error) {

	var profile *dto.DoctorProfileResponse

	result := database.DB.
		Table("users AS u").
		Select(`
			d.first_name,
			d.last_name,
			u.email,
			u.phone,
			d.professional_role,
			dept.department_name,
			d.hospital_address,
			d.experience,
			d.verification_status AS status
		`).
		Joins("JOIN doctors AS d ON d.user_id = u.user_id").
		Joins("LEFT JOIN departments AS dept ON dept.department_id = d.department_id").
		Where("u.user_id = ?", userID).
		Scan(&profile)

	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	logger.Log.Info("profile fetched",
		zap.Uint("userID", userID),
		zap.String("name", profile.FirstName+profile.LastName),
		zap.String("departmentName", profile.DepartmentName),
	)
	return profile, nil
}

func (r *doctorRepository) AddProfessionalExperience(doctorID uint, jobTitle string, period string, hospital string) error {
	experience := models.ProfessionalExperience{
		DoctorID: doctorID,
		Role:     jobTitle,
		Period:   period,
		Hospital: hospital,
	}

	err := database.DB.Create(&experience).Error

	return err

}

func (r *doctorRepository) UpdateDoctorProfile(tx *gorm.DB, doctor *models.Doctor) error {
	result := tx.
		Model(&models.Doctor{}).
		Where("doctor_id = ?", doctor.DoctorID).
		Select(
			"FirstName",
			"LastName",
			"ProfessionalRole",
			"DepartmentID",
			"Experience",
			"HospitalAddress",
		).
		Updates(doctor)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil

}
