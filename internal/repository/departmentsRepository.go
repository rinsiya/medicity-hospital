package repository

import (
	"medicity/database"
	"medicity/internal/dto"
	"medicity/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	GetAllDepartments() ([]dto.DepartmentResponse, error)
	GetDepartmentID(tx *gorm.DB, departmentName string)(*models.Department,error)
}

type departmentRepository struct{}

func NewDepartmentRepository() DepartmentRepository {
	return &departmentRepository{}
}
func (r *departmentRepository) GetDepartmentID(tx *gorm.DB, departmentName string) (*models.Department,error) {
var department *models.Department

    err := tx.
        Where("department_name = ?", departmentName).
        First(&department).Error
    if err != nil {
        return nil, err
    }

    return department, nil


}
func (r *departmentRepository) GetAllDepartments() ([]dto.DepartmentResponse, error) {

	var departments []models.Department
	var departmentResponse []dto.DepartmentResponse

	err := database.DB.
		Where("status = ?", models.DepartmentActive).
		Order("department_name ASC").
		Find(&departments).Error

	if err != nil {
		return nil, err
	}
	for _, department := range departments {
		departmentResponse = append(departmentResponse, dto.DepartmentResponse{
			DepartmentID:   department.DepartmentID,
			DepartmentName: department.DepartmentName,
		})
	}

	return departmentResponse, nil
}