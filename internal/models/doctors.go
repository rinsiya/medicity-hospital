package models

type VerificationStatus string

const (
	IncompleteProfile   VerificationStatus = "incomplete"
	PendingVerification VerificationStatus = "pending"
	Verified            VerificationStatus = "verified"
	Rejected            VerificationStatus = "rejected"
)

type Doctor struct {
	DoctorID uint `gorm:"primaryKey;column:doctor_id"`

	UserID uint `gorm:"not null;uniqueIndex"`

	FirstName string `gorm:"size:50;not null"`

	LastName string `gorm:"size:50;not null"`

	ProfessionalRole string `gorm:"size:100"`

	DepartmentID *uint `gorm:"index"`

	HospitalAddress string `gorm:"size:255"`

	Experience uint

	ConsultationFee int

	VerificationStatus VerificationStatus `gorm:"type:varchar(20);not null;default:'incomplete'"`
}
