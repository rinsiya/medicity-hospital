package handler

import (
	"errors"
	"medicity/internal/dto"
	"medicity/internal/models"
	"medicity/internal/service"
	"medicity/logger"
	"medicity/pkg/utils"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type doctorHandler struct {
	doctorService service.DoctorService
	fileService   service.FileService
}

func NewDoctorHandler(
	doctorService service.DoctorService,
	fileService service.FileService,
) *doctorHandler {

	logger.Log.Info("Doctor handler initialized")

	return &doctorHandler{
		doctorService: doctorService,
		fileService:   fileService,
	}
}

func (h *doctorHandler) GetUpcomingTimeSlots(c *gin.Context) {

	logger.Log.Info("Doctor availability page requested")

	userID, err := getUserID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	doctorID, err := getDoctorID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	logger.Log.Info("loading doctors time slots",
		zap.Uint("doctorID", doctorID), zap.Uint("userID", userID))

	slots, err := h.doctorService.GetUpcomingTimeSlots(doctorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch time slots"})
		return
	}

	c.HTML(
		http.StatusSeeOther,
		"doctorAvailability.html",
		gin.H{
			"slots": slots,
		},
	)

}

type CreateTimeSlotRequest struct {
	Date string `form:"date" binding:"required"`
	From string `form:"from" binding:"required"`
	To   string `form:"to" binding:"required"`
}

func (h *doctorHandler) CreateTimeSlot(c *gin.Context) {

	logger.Log.Info("Doctor time slot form submitted")

	var req CreateTimeSlotRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := getUserID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	doctorID, err := getDoctorID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	slot, err := h.doctorService.CreateTimeSlot(
		doctorID,
		req.Date,
		req.From,
		req.To,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true,
		"message": "time slot saved",
		"slot":    slot,
	})
}

// handler

func (h *doctorHandler) ShowAppointmentDetails(c *gin.Context) {

	logger.Log.Info(
		"fetching details of appointment",
		zap.String("role", "doctor"),
	)

	userID, err := getUserID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	doctorID, err := getDoctorID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	logger.Log.Info("loading doctors home page",
		zap.Uint("doctorID", doctorID), zap.Uint("userID", userID))
	doctor, err := h.doctorService.GetDoctorProfile(userID)
	if err != nil {

		logger.Log.Error("error fetching users : ",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Something went wrong. Please try again later.",
		})
		return
	}

	profilePhoto := h.fileService.GetProfilePhotoByUserID(userID)

	appointmentID, err := strconv.ParseInt(c.Param("appointment_id"), 10, 64)
	if err != nil || appointmentID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid appointment ID"})
		return
	}

	appointment, patient, err := h.doctorService.GetAppointmentDetailsByID(
		c.Request.Context(),
		appointmentID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load appointment"})
		return
	}

	c.HTML(http.StatusOK, "doctorAppointmentDetails.html", gin.H{
		"appointment":  appointment,
		"patient":      patient,
		"doctor":       doctor,
		"profilePhoto": profilePhoto.SecureURL,

		// "todayAppointments":     stats.TodayAppointments,
		// "pendingAppointments":   stats.PendingAppointments,
		// "cancelledAppointments": stats.CancelledAppointments,
		// "newPatients":           stats.NewPatients,
		// "wallet":                result,
	})
}

// Doctor Signup

func (h *doctorHandler) DoctorSignup(c *gin.Context) {

	logger.Log.Info("Doctor signup page requested")

	c.HTML(
		http.StatusOK,
		"doctorSignup.html",
		nil,
	)
}

// update doctor profile
func (h *doctorHandler) UpdateDoctorProfile(c *gin.Context) {
	logger.Log.Info("Doctor profile updation started")

	// Get user ID

	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	doctorID, err := getDoctorID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}

	logger.Log.Info(
		"Doctor user identified",
		zap.Uint("user_id", userID),
		zap.Uint("doctor_id", doctorID),
	)

	var input dto.DoctorUpdateProfile

	if err := c.ShouldBind(&input); err != nil {
		logger.Log.Error("Validation error", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid data provided. Please check your input and try again.",
		})
		return
	}

	logger.Log.Info(
		"Doctor user identified",
		zap.String("department", input.DepartmentName),
		zap.String("email", input.Email),
	)

	err = h.doctorService.UpdateDoctorProfile(&input, doctorID, userID)

	if err != nil {

		logger.Log.Error(
			"Failed to update doctor profile",
			zap.Uint("user_id", userID),
			zap.Uint("doctor_id", doctorID),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	logger.Log.Info(
		"Doctor profile updated successfully",
		zap.String("role", "doctor"),
		zap.Uint("doctorID", doctorID),
		zap.Uint("userID", userID),
	)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profile updated successfully",
	})

}

func (h *doctorHandler) UpdateDoctorProfilePhoto(c *gin.Context) {
	logger.Log.Info("Doctor profile photo updation started")

	// Get user ID

	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	doctorID, err := getDoctorID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}

	logger.Log.Info(
		"Doctor user identified",
		zap.Uint("user_id", userID),
		zap.Uint("doctor_id", doctorID),
	)

	var photoFile multipart.File
	var photoHeader *multipart.FileHeader

	file, header, err := c.Request.FormFile("photo")

	if err == nil {
		photoFile = file
		photoHeader = header

		defer photoFile.Close()
	} else if !errors.Is(err, http.ErrMissingFile) {
		logger.Log.Error(
			"Failed to read profile photo",
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Failed to read profile photo",
		})
		return
	}

	if photoFile != nil {

		photoFile, err := h.fileService.UpdateprofilePhoto(
			c.Request.Context(),
			userID,
			models.FileCategoryProfilePhoto,
			photoFile,
			photoHeader, "",
		)

		if err != nil {

			logger.Log.Error(
				"Failed to upload profile photo to Cloudinary",
				zap.String("role", "doctor"),
				zap.Uint("doctorID", doctorID),
				zap.Uint("userID", userID),
				zap.Error(err),
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Profile completed, but failed to upload profile photo",
			})
			return
		}

		logger.Log.Info(
			"Profile photo uploaded successfully",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Uint("userID", userID),
		)
		c.JSON(http.StatusOK, gin.H{
			"success":      true,
			"profilePhoto": photoFile.SecureURL,
			"message":      "Profile photo updated",
		})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,

		"message": "Profile photo update failed",
	})

}

// Doctor Dashboard

func (h *doctorHandler) Dashboard(c *gin.Context) {

	doctorID := c.GetUint("RoleID")

	logger.Log.Info(
		"Doctor dashboard requested",
		zap.Uint("doctor_id", doctorID),
	)

	doctor := h.doctorService.GetDoctorByID(doctorID)
	doctorStatus := doctor.VerificationStatus
	logger.Log.Info(
		"Doctor profile fetched",
		zap.Uint("doctor_id", doctorID),
		zap.String("profile_status", string(doctorStatus)),
	)

	switch doctorStatus {
	case "incomplete":
		logger.Log.Info(
			"Showing doctor complete profile page",
			zap.Uint("doctor_id", doctorID),
		)

		c.HTML(
			http.StatusOK,
			"doctorCompleteProfile.html", gin.H{})
	case "completeLevel1":
		logger.Log.Info(
			"Showing doctor complete profile level 2 page",
			zap.Uint("doctor_id", doctorID),
		)

		c.HTML(
			http.StatusOK,
			"doctorCompleteProfile2.html", gin.H{})
	case "completeLevel2":
		logger.Log.Info(
			"Showing doctor complete profile level 3 page",
			zap.Uint("doctor_id", doctorID),
		)

		c.HTML(
			http.StatusOK,
			"doctorCompleteProfile3.html", gin.H{})
	case "pending":
		logger.Log.Info(
			"Showing doctor dashboard waiting for verification",
			zap.Uint("doctor_id", doctorID),
		)

		h.DoctorHome(c)

	case "verified":

		logger.Log.Info(
			"Showing doctor home page",
			zap.Uint("doctor_id", doctorID),
		)

		h.DoctorDashboard(c)
	case "rejected":
		logger.Log.Info(
			"Showing rejected doctor home page",
			zap.Uint("doctor_id", doctorID),
		)

		c.HTML(http.StatusOK, "doctorRejected.html", nil)
	}
}

//doctor dashboard for verified doctor

func (h *doctorHandler) DoctorDashboard(c *gin.Context) {

	logger.Log.Info(
		"Doctor home request started",
		zap.String("role", "doctor"),
	)

	userID, err := getUserID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	doctorID, err := getDoctorID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	logger.Log.Info("loading doctors home page",
		zap.Uint("doctorID", doctorID), zap.Uint("userID", userID))
	doctor, err := h.doctorService.GetDoctorProfile(userID)
	if err != nil {

		logger.Log.Error("error fetching users : ",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Something went wrong. Please try again later.",
		})
		return

	}
	profilePhoto := h.fileService.GetProfilePhotoByUserID(userID)
	stats, err := h.doctorService.GetDashboardData(doctorID)
	if err != nil {
		logger.Log.Error("Failed to load doctor dashboard", zap.Error(err))
		c.HTML(http.StatusInternalServerError, "doctorDashboard.html", gin.H{
			"message": "Could not load the dashboard. Statistics shown might not be correct",
		})
		return
	}
	result, err := h.doctorService.GetWalletDashboard(
		doctorID,
		time.Now(),
		time.Local,
	)
	if err != nil {
		logger.Log.Error("Failed to load doctor wallet dashboard",
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)

		c.HTML(http.StatusInternalServerError, "doctorDashboard.html", gin.H{
			"message": "Could not load the dashboard. Statistics shown might not be correct",
		})

	}

	c.HTML(http.StatusOK,
		"doctorDashboard.html",
		gin.H{"doctor": doctor,
			"profilePhoto":          profilePhoto.SecureURL,
			"todayAppointments":     stats.TodayAppointments,
			"pendingAppointments":   stats.PendingAppointments,
			"cancelledAppointments": stats.CancelledAppointments,
			"newPatients":           stats.NewPatients,
			"wallet":                result,
		})

}

// doctor home page after completing profile
func (h *doctorHandler) DoctorHome(c *gin.Context) {

	logger.Log.Info(
		"Doctor home request started",
		zap.String("role", "doctor"),
	)

	userID, err := getUserID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get user ID",
			zap.String("role", "doctor"),
			zap.Uint("userID", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}
	doctorID, err := getDoctorID(c)
	if err != nil {
		logger.Log.Error(
			"Failed to get doctor ID",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}
	logger.Log.Info("loading doctors home page",
		zap.Uint("doctorID", doctorID), zap.Uint("userID", userID))
	profile, err := h.doctorService.GetDoctorProfile(userID)
	if err != nil {

		logger.Log.Error("error fetching users : ",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Something went wrong. Please try again later.",
		})
		return

	}
	profilePhoto := h.fileService.GetProfilePhotoByUserID(userID)

	documents, err := h.fileService.GetDoctorDocuments(userID)
	if err != nil {

		logger.Log.Error("error fetching users : ",
			zap.Error(err))

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Something went wrong. Please try again later.",
		})
		return

	}
	logger.Log.Info("documents fetched",
		zap.Uint("userID", userID))
	experience, err := h.doctorService.GetDoctorExperience(doctorID)
	logger.Log.Info("experience details fetched",
		zap.Uint("userID", userID))
	c.HTML(http.StatusOK,
		"doctorWaitingForVerification.html",
		gin.H{"profile": profile,
			"profilePhoto": profilePhoto.SecureURL,
			"documents":    documents,
			"experience":   experience,
		})

}

// Change Password
func (h *doctorHandler) ChangePassword(c *gin.Context) {

	logger.Log.Info("Doctor change password page requested")

	c.HTML(
		http.StatusOK,
		"changePassword.html",
		nil,
	)
}

// Logout
func (h *doctorHandler) Logout(c *gin.Context) {

	logger.Log.Info("Doctor logout requested")
	utils.Logout(c, "/doctor/login")
	logger.Log.Info("Doctor logged out successfully")
}

// Update Password

func (h *doctorHandler) UpdatePassword(c *gin.Context) {

	logger.Log.Info("Doctor password update requested")

	// Password update logic will be implemented here.
}

// find user id
func getUserID(c *gin.Context) (uint, error) {
	value, exists := c.Get("UserID")
	if !exists {
		return 0, errors.New("user ID not found")
	}

	id, ok := value.(uint)
	if !ok {
		return 0, errors.New("invalid user ID type")
	}

	return id, nil
}

func getDoctorID(c *gin.Context) (uint, error) {
	value, exists := c.Get("RoleID")
	if !exists {
		return 0, errors.New("doctor ID not found")
	}

	id, ok := value.(uint)
	if !ok {
		return 0, errors.New("invalid doctor ID type")
	}

	return id, nil
}

// Submit Doctor Verification

func (h *doctorHandler) CompleteProfileStep1(c *gin.Context) {

	logger.Log.Info("Doctor profile submission started")

	// Get user ID

	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	doctorID, err := getDoctorID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}

	logger.Log.Info(
		"Doctor user identified",
		zap.Uint("user_id", userID),
		zap.Uint("doctor_id", doctorID),
	)

	var input dto.DoctorCompleteProfile1

	if err := c.ShouldBind(&input); err != nil {
		logger.Log.Error("Validation error", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid data provided. Please check your input and try again.",
		})
		return
	}

	err = h.doctorService.CompleteProfile1(&input, doctorID)

	if err != nil {

		logger.Log.Error(
			"Failed to fetch doctor basic profile",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	var photoFile multipart.File
	var photoHeader *multipart.FileHeader

	file, header, err := c.Request.FormFile("photo")

	if err == nil {
		photoFile = file
		photoHeader = header

		defer photoFile.Close()
	} else if !errors.Is(err, http.ErrMissingFile) {
		logger.Log.Error(
			"Failed to read profile photo",
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Failed to read profile photo",
		})
		return
	}

	if photoFile != nil {

		_, err := h.fileService.UploadFile(
			c.Request.Context(),
			userID,
			models.FileCategoryProfilePhoto,
			photoFile,
			photoHeader, "",
		)

		if err != nil {

			logger.Log.Error(
				"Failed to upload profile photo to Cloudinary",
				zap.String("role", "doctor"),
				zap.Uint("doctorID", doctorID),
				zap.Uint("userID", userID),
				zap.Error(err),
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Profile completed, but failed to upload profile photo",
			})
			return
		}

		logger.Log.Info(
			"Profile photo uploaded successfully",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Uint("userID", userID),
		)
	}

	logger.Log.Info(
		"Doctor profile level 1 completed successfully",
		zap.String("role", "doctor"),
		zap.Uint("doctorID", doctorID),
		zap.Uint("userID", userID),
	)

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Profile level 1 completed successfully",
		"redirect": "/doctor/completeProfileStep2",
	})

}

//doctor complete profiile level 2

func (h *doctorHandler) CompleteProfileStep2(c *gin.Context) {
	status := models.VerificationStatus("completeLevel1")
	err := h.doctorService.UpdateDoctorStatus(c.GetUint("UserID"), status)
	if err != nil {
		logger.Log.Error(
			"Failed to update doctor status",
			zap.Uint("userID", c.GetUint("UserID")),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed!! Try again",
		})
		return
	}

	logger.Log.Info("Doctor profile level 2 page requested")

	h.Dashboard(c)
}

func (h *doctorHandler) CompleteProfileStep3(c *gin.Context) {
	logger.Log.Info("Doctor profile level 3 page requested")
	err := h.doctorService.UpdateDoctorStatus(c.GetUint("UserID"), models.VerificationStatus("completeLevel2"))
	if err != nil {
		logger.Log.Error(
			"Failed to update doctor status",
			zap.Uint("userID", c.GetUint("UserID")),
			zap.Error(err),
		)
	} else {
		logger.Log.Info(
			"updated doctor status",
			zap.Uint("userID", c.GetUint("UserID")),
			zap.Error(err),
		)
	}
	h.Dashboard(c)
}

func (h *doctorHandler) UploadDocument(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	doctorID, err := getDoctorID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}

	var document multipart.File
	var docHeader *multipart.FileHeader

	file, header, err := c.Request.FormFile("file")

	if err == nil {
		document = file
		docHeader = header

		defer document.Close()
	} else if !errors.Is(err, http.ErrMissingFile) {
		logger.Log.Error(
			"Failed to read document",
			zap.Uint("doctorID", doctorID),
			zap.Error(err),
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Failed to read document",
		})
		return
	}
	category := models.FileCategory(c.PostForm("category"))

	remarks := c.PostForm("remarks")
	if document != nil {

		_, err := h.fileService.UploadFile(
			c.Request.Context(),
			userID,
			category,
			document,
			docHeader,
			remarks,
		)

		if err != nil {

			logger.Log.Error(
				"Failed to upload document to Cloudinary",
				zap.String("role", "doctor"),
				zap.Uint("doctorID", doctorID),
				zap.Uint("userID", userID),
				zap.Error(err),
			)
			logger.Log.Info(
				"Document uploaded successfully",
				zap.String("role", "doctor"),
				zap.Uint("doctorID", doctorID),
				zap.Uint("userID", userID),
			)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "but failed to upload document",
			})
			return

		}

	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Document uploaded successfully",
	})

}
func (h *doctorHandler) AddExperience(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	doctorID, err := getDoctorID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid doctor ID",
		})
		return
	}

	jobTitle := c.PostForm("jobTitle")
	period := c.PostForm("period")
	hospital := c.PostForm("hospital")
	err = h.doctorService.AddProfessionalExperience(doctorID, userID, jobTitle, period, hospital)
	if err != nil {
		logger.Log.Error(
			"Failed to add professional experience",
			zap.String("role", "doctor"),
			zap.Uint("doctorID", doctorID),
			zap.Uint("userID", userID),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to add professional experience",
		})
		return
	}

	logger.Log.Info(
		"Professional experience added successfully",
		zap.String("role", "doctor"),
		zap.Uint("doctorID", doctorID),
		zap.Uint("userID", userID),
	)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Professional experience added successfully",
	})

}

func (h *doctorHandler) SubmitForVerification(c *gin.Context) {
	logger.Log.Info("Doctor prpofile submitted for verification")
	err := h.doctorService.UpdateDoctorStatus(c.GetUint("UserID"), models.VerificationStatus("pending"))
	if err != nil {
		logger.Log.Error(
			"Failed to update doctor status",
			zap.Uint("userID", c.GetUint("UserID")),
			zap.Error(err),
		)
	} else {
		logger.Log.Info(
			"updated doctor status",
			zap.Uint("userID", c.GetUint("UserID")),
			zap.Error(err),
		)
	}
	h.Dashboard(c)

}

// delete experience
func (h *doctorHandler) DeleteExperience(c *gin.Context) {

	experienceID := c.Param("experienceID")
	err := h.doctorService.DeleteExperience(experienceID)
	if err != nil {
		logger.Log.Error(
			"Failed to delete experience",
			zap.String("experienceID", experienceID),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete experience",
		})
		return
	}
	logger.Log.Info(
		"deleted experience",
		zap.String("experienceID", experienceID),
		zap.Error(err),
	)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "experience entry deleted successfully",
	})

}

// Get Doctor Basic Profile

func (h *doctorHandler) GetDoctorProfile(c *gin.Context) {

	logger.Log.Info(
		"Doctor profile requested",
	)

	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	logger.Log.Info(
		"Fetching doctor basic profile",
		zap.Uint("user_id", userID),
	)

	profile, err := h.doctorService.GetDoctorProfile(userID)

	if err != nil {

		logger.Log.Error(
			"Failed to fetch doctor basic profile",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	logger.Log.Info(
		"Doctor basic profile fetched successfully",
		zap.Uint("user_id", userID),
	)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"profile": profile,
	})
}

// func (h *doctorHandler) GetProfileToSubmit(c *gin.Context) {

// 	logger.Log.Info(
// 		"Doctor profile requested",
// 	)
// 	userID, err := getUserID(c)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{
// 			"success": false,
// 			"message": "Invalid user ID",
// 		})
// 		return
// 	}

// 	doctorID, err := getDoctorID(c)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{
// 			"success": false,
// 			"message": "Invalid doctor ID",
// 		})
// 		return
// 	}

// 	profile, err := h.doctorService.GetProfileToSubmit(userID, doctorID)

// 	c.JSON(
// 		http.StatusOK, gin.H{
// 			"success": true,
// 			"profile": profile,
// 		},
// 	)

// }
