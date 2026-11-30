package models

type ProfessionalExperience struct {
	ExperienceID uint   `gorm:"primaryKey"`
	DoctorID     uint   `gorm:"not null;index"`
	Role         string `gorm:"type:text;not null"`
	Period       string `gorm:"type:varchar(50);not null"`
	Hospital     string `gorm:"type:varchar(100);not null"`
}
