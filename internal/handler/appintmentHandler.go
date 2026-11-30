package handler

import (
	"math"
	"medicity/internal/service"
	"medicity/logger"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AppointmentHandler interface {
	GetRecentAppointmentsForPatient(c *gin.Context)
	GetPatientAppointments(c *gin.Context)
	GetDoctorAppointments(c *gin.Context)
	GetRecentAppointmentsForDoctor(c *gin.Context)
	//ShowAppointmentDetails(c *gin.Context)
}

type appointmentHandler struct {
	appointmentService service.AppointmentService
	patientService     service.PatientService
}

func NewAppointmentHandler(appointmentService service.AppointmentService, patientService service.PatientService) AppointmentHandler {
	return &appointmentHandler{
		appointmentService: appointmentService,
		patientService:     patientService,
	}
}


func (h *appointmentHandler) GetRecentAppointmentsForDoctor(c *gin.Context) {

	logger.Log.Info(
		"start fetching appointments",
	)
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

	appointments, err := h.appointmentService.GetRecentAppointmentsForDoctor(doctorID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch recent appointments",
		})
		return
	}

	if doctorID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Doctor not authenticated",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"appointments": appointments,
	})
}

func (h *appointmentHandler) GetRecentAppointmentsForPatient(c *gin.Context) {

	//userIDValue, userExists := c.Get("UserID")
	patientID, exists := c.Get("RoleID")
	if !exists {
		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "User not authenticated",
			},
		)
		return
	}

	appointments, err := h.appointmentService.GetRecentAppointmentsForPatient(uint(patientID.(uint)))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch recent appointments",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"appointments": appointments,
	})

	if patientID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Patient not authenticated",
		})
		return
	}
}

func (h *appointmentHandler) GetPatientAppointments(c *gin.Context) {

	patientID := c.GetUint("RoleID")
	if patientID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Patient not authenticated",
		})
		return
	}
	page := 1
	if pageParam := c.Query("page"); pageParam != "" {
		parsedPage, err := strconv.Atoi(pageParam)
		if err != nil || parsedPage < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid page number",
			})
			return
		}
		page = parsedPage
	}

	const pageSize = 10

	appointments, total, err := h.appointmentService.GetPatientAppointments(
		uint(patientID),
		page,
		pageSize,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch appointments",
		})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"appointments": appointments,
		"pagination": gin.H{
			"current_page": page,
			"page_size":    pageSize,
			"total_items":  total,
			"total_pages":  totalPages,
		},
	})
}

func (h *appointmentHandler) GetDoctorAppointments(c *gin.Context) {

	logger.Log.Info(
		"start fetching all appointments",
	)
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

	page := 1
	if pageParam := c.Query("page"); pageParam != "" {
		parsedPage, err := strconv.Atoi(pageParam)
		if err != nil || parsedPage < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid page number",
			})
			return
		}
		page = parsedPage
	}

	const pageSize = 10

	appointments, total, err := h.appointmentService.GetDoctorAppointments(
		doctorID,
		page,
		pageSize,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch appointments",
		})
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	c.HTML(http.StatusOK, "doctorAppointments.html", gin.H{
		"success":      true,
		"appointments": appointments,
		"pagination": gin.H{
			"current_page": page,
			"page_size":    pageSize,
			"total_items":  total,
			"total_pages":  totalPages,
			 "previous_page": page - 1,
    "next_page":     page + 1,
		},
	})
}

//func (h *appointmentHandler) ShowAppointmentDetails(c *gin.Context) {}