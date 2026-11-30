package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"medicity/internal/models"
	"medicity/internal/repository"
	"medicity/pkg/storage"

	"github.com/google/uuid"
)

type FileService interface {
	GetRecentFilesByUserID(userID uint) ([]models.File, error)
	UploadFile(ctx context.Context, userID uint, category models.FileCategory, file multipart.File, header *multipart.FileHeader, remarks string) (*models.File, error)
	UpdateprofilePhoto(ctx context.Context, userID uint, category models.FileCategory, file multipart.File, header *multipart.FileHeader, remarks string) (*models.File, error)

	GetProfilePhotoByUserID(userID uint) *models.File
	GetDoctorDocuments(userID uint) ([]models.File, error)
	DeleteFile(ctx context.Context, fileID string) error
}

type fileService struct {
	fileRepo   repository.FileRepository
	cloudinary *storage.CloudinaryStorage
	doctorRepo repository.DoctorRepository
}

func NewFileService(
	doctorRepo repository.DoctorRepository,
	fileRepo repository.FileRepository,
	cloudinary *storage.CloudinaryStorage,
) FileService {

	return &fileService{
		doctorRepo: doctorRepo,
		fileRepo:   fileRepo,
		cloudinary: cloudinary,
	}
}

func (s *fileService) UpdateprofilePhoto(ctx context.Context, userID uint, category models.FileCategory, file multipart.File, header *multipart.FileHeader, remarks string) (*models.File, error) {

	// Validate category
	if !isValidFileCategory(category) {
		return nil, fmt.Errorf("invalid file category")
	}

	// Validate file
	if err := validateFile(category, header); err != nil {
		return nil, err
	}

	// Generate unique ID
	fileID := uuid.New().String()

	// Generate Cloudinary public ID
	publicID := generatePublicID(
		category,
		userID,
		fileID,
	)

	if publicID == "" {
		return nil, fmt.Errorf("failed to generate file public ID")
	}

	// Upload to Cloudinary

	result, err := s.cloudinary.Upload(
		ctx,
		file,
		publicID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Create database record
	dbFile := &models.File{
		UserID:       userID,
		Category:     category,
		PublicID:     result.PublicID,
		SecureURL:    result.SecureURL,
		FileName:     header.Filename,
		FileType:     header.Header.Get("Content-Type"),
		ResourceType: result.ResourceType,
		Remarks:      remarks,
	}

	// Save metadata in database
	if err := s.fileRepo.Create(dbFile); err != nil {
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}
	return dbFile, nil
}

func (s *fileService) GetProfilePhotoByUserID(userID uint) *models.File {
	return s.fileRepo.GetProfilePhotoByUserID(userID)

}

func (s *fileService) GetRecentFilesByUserID(
	userID uint,
) ([]models.File, error) {

	return s.fileRepo.GetRecentFilesByUserID(userID)
}

func (s *fileService) DeleteFile(ctx context.Context, fileID string) error {
	publicID := s.fileRepo.GetFilePublicID(fileID)
	err := s.cloudinary.Delete(ctx, publicID)
	if err != nil {
		return fmt.Errorf("failed to delete file from cloudinary: %w", err)
	}

	err = s.fileRepo.DeleteFile(fileID)
	if err != nil {
		return fmt.Errorf("failed to delete file metadata from database: %w", err)
	}

	return nil
}
func (s *fileService) UploadFile(ctx context.Context,
	userID uint,
	category models.FileCategory,
	file multipart.File,
	header *multipart.FileHeader, remarks string) (*models.File, error) {

	// Validate category
	if !isValidFileCategory(category) {
		return nil, fmt.Errorf("invalid file category")
	}

	// Validate file
	if err := validateFile(category, header); err != nil {
		return nil, err
	}

	// Generate unique ID
	fileID := uuid.New().String()

	// Generate Cloudinary public ID
	publicID := generatePublicID(
		category,
		userID,
		fileID,
	)

	if publicID == "" {
		return nil, fmt.Errorf("failed to generate file public ID")
	}

	// Upload to Cloudinary

	result, err := s.cloudinary.Upload(
		ctx,
		file,
		publicID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Create database record
	dbFile := &models.File{
		UserID:       userID,
		Category:     category,
		PublicID:     result.PublicID,
		SecureURL:    result.SecureURL,
		FileName:     header.Filename,
		FileType:     header.Header.Get("Content-Type"),
		ResourceType: result.ResourceType,
		Remarks:      remarks,
	}

	// Save metadata in database
	if err := s.fileRepo.Create(dbFile); err != nil {
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}
	return dbFile, nil
}

func generatePublicID(category models.FileCategory,
	userID uint,
	fileID string,
) string {

	switch category {

	case models.FileCategoryProfilePhoto:

		return fmt.Sprintf(
			"medicity/profile_photos/user_%d_%s",
			userID,
			fileID,
		)

	case models.FileCategoryMedicalReport:

		return fmt.Sprintf(
			"medicity/medical_reports/patient_%d_%s",
			userID,
			fileID,
		)

	case models.FileCategoryDoctorCertificate:

		return fmt.Sprintf(
			"medicity/doctor_certificates/doctor_%d_%s",
			userID,
			fileID,
		)

	case models.FileCategoryIdentityProof:

		return fmt.Sprintf(
			"medicity/identity_proofs/user_%d_%s",
			userID,
			fileID,
		)

	case models.FileCategoryExperienceProof:

		return fmt.Sprintf(
			"medicity/other/user_%d_%s",
			userID,
			fileID,
		)

	default:
		return ""
	}
}

func (s *fileService) GetDoctorDocuments(userID uint) ([]models.File, error) {
	return s.fileRepo.GetDoctorDocuments(userID)

}
