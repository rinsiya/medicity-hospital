package repository

import (


	"medicity/database"
	"medicity/internal/dto"
	"medicity/internal/models"
	"time"
	"gorm.io/gorm"
)

type AppointmentRepository interface {
	CreateAppointment(tx *gorm.DB, appointment *models.Appointment) error
	GetLastFiveByPatientID(patientID uint) ([]dto.RecentAppointment, error)
	GetLastFiveByDoctorID(doctorID uint) ([]RecentAppointment, error)

	GetAppointmentsByPatientID(patientID uint, page int, pageSize int) ([]dto.PatientAppointment, int64, error)
	GetDashboardStats(doctorID uint, now time.Time, location *time.Location) (DoctorDashboardStats, error)
	GetAppointmentsByDoctorID(doctorID uint, page int, pageSize int) ([]RecentAppointment, int64, error)

}

type appointmentRepository struct{}

func NewAppointmentRepository() AppointmentRepository {
	return &appointmentRepository{}
}

type DoctorDashboardStats struct {
	TodayAppointments     int64 `json:"todayAppointments"`
	PendingAppointments   int64 `json:"pendingAppointments"`
	CancelledAppointments int64 `json:"cancelledAppointments"`
	NewPatients           int64 `json:"newPatients"`
}
type RecentAppointment struct {
	PatientName   string    `gorm:"column:patient_name" json:"patientName"`
	Dob           time.Time `gorm:"column:dob" json:"dob"`
	Gender        string    `gorm:"column:gender" json:"gender"`
	MeetingExpiry time.Time `gorm:"column:meeting_expiry" json:"meetingExpiry"`
	DateTime      time.Time `gorm:"column:date_time" json:"dateTime"`
	Status        string    `gorm:"column:status" json:"status"`
}




// GetDashboardStats returns today's appointment and patient counts.
// Pass the location used by the application to determine the start of today.
func (r *appointmentRepository) GetDashboardStats(doctorID uint, now time.Time, location *time.Location) (DoctorDashboardStats, error) {
	var stats DoctorDashboardStats

	if location == nil {
		location = time.UTC
	}

	localNow := now.In(location)
	startOfDay := time.Date(
		localNow.Year(), localNow.Month(), localNow.Day(),
		0, 0, 0, 0, location,
	)
	startOfNextDay := startOfDay.AddDate(0, 0, 1)

	err := database.DB.Raw(`
		SELECT
			COUNT(*) AS today_appointments,
			COUNT(CASE WHEN status = ? THEN 1 END) AS pending_appointments,
			COUNT(CASE WHEN status = ? THEN 1 END) AS cancelled_appointments
		FROM appointments
		WHERE doctor_id = ?
		  AND date_time >= ?
		  AND date_time < ?
	`,
		"confirmed",
		"cancelled",
		doctorID,
		startOfDay,
		startOfNextDay,
	).Scan(&stats).Error
	if err != nil {
		return DoctorDashboardStats{}, err
	}

	err = database.DB.Raw(`
		SELECT COUNT(DISTINCT a.patient_id) AS new_patients
		FROM appointments AS a
		JOIN patients AS p ON p.patient_id = a.patient_id
		WHERE a.doctor_id = ?
		  AND a.date_time >= ?
		  AND a.date_time < ?
		  AND p.created_at >= ?
		  AND p.created_at < ?
	`,
		doctorID,
		startOfDay,
		startOfNextDay,
		startOfDay,
		startOfNextDay,
	).Scan(&stats).Error
	if err != nil {
		return DoctorDashboardStats{}, err
	}

	return stats, nil
}

func (r *appointmentRepository) CreateAppointment(tx *gorm.DB, appointment *models.Appointment) error {
	return tx.Create(appointment).Error
}

func (r *appointmentRepository) GetLastFiveByPatientID(patientID uint) ([]dto.RecentAppointment, error) {

	var appointments []dto.RecentAppointment

	err := database.DB.
		Table("appointments").
		Select(`
appointments.appointment_id,
appointments.date_time,
CONCAT(doctors.first_name, ' ', doctors.last_name) AS doctor_name,
doctors.professional_role AS professional_role,
appointments.status AS status
`).
		Joins(`
		JOIN doctors
		ON doctors.doctor_id = appointments.doctor_id
	`).
		Where("patient_id = ?", patientID).
		Order("date_time DESC").
		Limit(5).
		Find(&appointments).Error

	if err != nil {
		return nil, err
	}

	return appointments, nil
}

func (r *appointmentRepository) GetLastFiveByDoctorID(doctorID uint) ([]RecentAppointment, error) {

	var appointments []RecentAppointment

	err := database.DB.
		Table("appointments").
		Select(`
        CONCAT(patients.first_name, ' ', patients.last_name) AS patient_name,
        patients.dob AS dob,
        patients.gender AS gender,
appointments.appointment_id,

        appointments.date_time AS date_time,
		appointments.meeting_expiry AS meeting_expiry,
        appointments.status AS status
    `).
		Joins(`
        JOIN patients
          ON patients.patient_id = appointments.patient_id
    `).
		Where("appointments.doctor_id = ?", doctorID).
		Order("appointments.date_time DESC").
		Limit(5).
		Scan(&appointments).Error
	if err != nil {
		return nil, err
	}

	return appointments, nil
}
func (r *appointmentRepository) GetAppointmentsByPatientID(patientID uint, page int, pageSize int) ([]dto.PatientAppointment, int64, error) {

	var appointments []dto.PatientAppointment
	var total int64

	offset := (page - 1) * pageSize

	err := database.DB.
		Table("appointments").
		Where("appointments.patient_id = ?", patientID).
		Count(&total).Error

	if err != nil {
		return nil, 0, err
	}

	err = database.DB.
		Table("appointments").
		Select(`
            appointments.appointment_id,
            appointments.date_time,
            appointments.doctor_id,
            CONCAT(doctors.first_name, ' ', doctors.last_name) AS doctor_name,
            doctors.professional_role AS professional_role,
            departments.department_name AS department_name,
            appointments.status
        `).
		Joins(`
            JOIN doctors
            ON doctors.doctor_id = appointments.doctor_id
        `).
		Joins(`
            LEFT JOIN departments
            ON departments.department_id = doctors.department_id
        `).
		Where("appointments.patient_id = ?", patientID).
		Order("appointments.date_time DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&appointments).Error

	if err != nil {
		return nil, 0, err
	}

	return appointments, total, nil
}

func (r *appointmentRepository) GetAppointmentsByDoctorID(doctorID uint, page int, pageSize int) ([]RecentAppointment, int64, error) {

	var appointments []RecentAppointment
	var total int64

	offset := (page - 1) * pageSize

	err := database.DB.
		Table("appointments").
		Where("appointments.doctor_id = ?", doctorID).
		Count(&total).Error

	if err != nil {
		return nil, 0, err
	}

	err = database.DB.
		Table("appointments").
		Select(`
        CONCAT(patients.first_name, ' ', patients.last_name) AS patient_name,
        patients.patient_id AS patient_id,
        patients.gender AS gender,
		appointments.meeting_expiry AS meeting_expiry,
        appointments.date_time AS date_time,
        appointments.status AS status
    `).
		Joins(`
        JOIN patients
          ON patients.patient_id = appointments.patient_id
    `).
		Where("appointments.doctor_id = ?", doctorID).
		Order("appointments.date_time DESC").
		Limit(pageSize).
		Offset(offset).
		Scan(&appointments).Error

	if err != nil {
		return nil, 0, err
	}

	return appointments, total, nil
}
