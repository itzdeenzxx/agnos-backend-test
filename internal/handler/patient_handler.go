package handler

import (
	"net/http"

	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/service"
	"github.com/agnos-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type PatientHandler struct {
	service service.PatientService
	logger  *zap.Logger
}

func NewPatientHandler(service service.PatientService, logger *zap.Logger) *PatientHandler {
	return &PatientHandler{
		service: service,
		logger:  logger,
	}
}

// @Summary     Search for patients
// @Description Search patients by various criteria. Returns only patients belonging to the staff's hospital.
// @Tags        Patient
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       request body     dto.SearchPatientRequest true "Search criteria"
// @Success     200     {object} utils.APIResponse{data=dto.PaginatedPatientResponse}
// @Failure     400     {object} utils.APIResponse
// @Failure     401     {object} utils.APIResponse
// @Router      /patient/search [post]
func (h *PatientHandler) SearchPatients(c *gin.Context) {
	var req dto.SearchPatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestError(c, "Invalid request body")
		return
	}

	hospital, exists := c.Get("hospital")
	if !exists {
		utils.UnauthorizedError(c, "Hospital information not found")
		return
	}

	resp, err := h.service.SearchPatients(c.Request.Context(), req, hospital.(string))
	if err != nil {
		h.logger.Error("Patient search failed",
			zap.Error(err),
			zap.String("hospital", hospital.(string)),
		)
		utils.InternalError(c)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, resp)
}
