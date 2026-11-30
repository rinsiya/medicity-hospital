package dto

type DoctorCompleteProfile1 struct {
	ProfessionalRole string `json:"professional_role" form:"professional_role"`
	DepartmentID     uint   `json:"department_id" form:"department_id"`
	HospitalAddress  string `json:"hospital_address" form:"hospital_address"`
	Experience       uint   `json:"experience" form:"experience"`
}

type DoctorQualificationInput struct {
	Qualification string `json:"qualification"`
	Branch        string `json:"branch"`
	University    string `json:"university"`
	Year          uint16 `json:"year"`
}

type DoctorExperienceInput struct {
	Experience string `json:"experience"`
}
type DoctorProfileResponse struct {
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	ProfessionalRole string `json:"professional_role"`
	DepartmentName   string `json:"department_name"`
	HospitalAddress  string `json:"hospital_address"`
	Experience       uint   `json:"experience"`
	Status           string `json:"status"`
}
type DoctorUpdateProfile struct {
	FirstName        string `form:"firstName" binding:"required"`
	LastName         string `form:"lastName" binding:"required"`
	Email            string `form:"email" binding:"required,email"`
	Phone            string `form:"phone" binding:"required"`
	ProfessionalRole string `form:"professionalRole" binding:"required"`
	DepartmentName   string `form:"departmentName" binding:"required"`
	HospitalAddress  string `form:"hospitalAddress" binding:"required"`
	Experience       uint   `form:"experience" binding:"required"`
}
