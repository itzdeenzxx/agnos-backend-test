package handler

import (
	"net/http"

	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/service"
	"github.com/agnos-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type StaffHandler struct {
	service service.StaffService
	logger  *zap.Logger
}

func NewStaffHandler(service service.StaffService, logger *zap.Logger) *StaffHandler {
	return &StaffHandler{
		service: service,
		logger:  logger,
	}
}

// @Summary     Create a new staff account
// @Description Register a new hospital staff member
// @Tags        Staff
// @Accept      json
// @Produce     json
// @Param       request body     dto.CreateStaffRequest true "Staff registration data"
// @Success     201     {object} utils.APIResponse{data=dto.StaffResponse}
// @Failure     400     {object} utils.APIResponse
// @Failure     500     {object} utils.APIResponse
// @Router      /staff/create [post]
func (h *StaffHandler) CreateStaff(c *gin.Context) {
	var req dto.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestError(c, "Invalid request body")
		return
	}

	if err := utils.ValidateStruct(req); err != nil {
		utils.BadRequestError(c, utils.FormatValidationErrors(err))
		return
	}

	resp, err := h.service.CreateStaff(req)
	if err != nil {
		if err.Error() == "username already exists" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.InternalError(c)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, resp)
}

// @Summary     Staff login
// @Description Authenticate a staff member and return a JWT token
// @Tags        Staff
// @Accept      json
// @Produce     json
// @Param       request body     dto.LoginRequest true "Login credentials"
// @Success     200     {object} utils.APIResponse{data=dto.LoginResponse}
// @Failure     400     {object} utils.APIResponse
// @Failure     401     {object} utils.APIResponse
// @Router      /staff/login [post]
func (h *StaffHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestError(c, "Invalid request body")
		return
	}

	if err := utils.ValidateStruct(req); err != nil {
		utils.BadRequestError(c, utils.FormatValidationErrors(err))
		return
	}

	resp, err := h.service.Login(req)
	if err != nil {
		if err.Error() == "invalid credentials" {
			utils.UnauthorizedError(c, "Invalid username or password")
			return
		}
		utils.InternalError(c)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, resp)
}
