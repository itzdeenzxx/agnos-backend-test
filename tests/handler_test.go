package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos-backend/internal/client"
	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/handler"
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/repository"
	"github.com/agnos-backend/internal/service"
	"github.com/agnos-backend/internal/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const testJWTSecret = "test-secret-key-for-handler-tests"

// setupTestRouter creates a Gin router with mocked services for handler testing.
func setupTestRouter(
	mockStaffRepo *MockStaffRepository,
	mockPatientRepo *MockPatientRepository,
	mockHospitalClient *MockHospitalClient,
) *http.ServeMux {
	// We use a simple approach: create services, handlers, and wire the router
	return nil // placeholder, we use the real router.Setup below
}

// helper to build a full router with mock dependencies
func buildTestRouter(
	mockStaffRepo *MockStaffRepository,
	mockPatientRepo *MockPatientRepository,
	mockHospitalClient *MockHospitalClient,
) http.Handler {
	logger, _ := zap.NewDevelopment()
	cfg := newTestConfig()
	cfg.JWTSecret = testJWTSecret

	staffSvc := service.NewStaffService(mockStaffRepo, cfg, logger)
	patientSvc := service.NewPatientService(mockPatientRepo, mockHospitalClient, logger)

	staffHandler := handler.NewStaffHandler(staffSvc, logger)
	patientHandler := handler.NewPatientHandler(patientSvc, logger)

	// Use a minimal gin router without swagger (avoid import issues)
	return setupGinRouter(staffHandler, patientHandler, testJWTSecret, logger)
}

func setupGinRouter(
	staffHandler *handler.StaffHandler,
	patientHandler *handler.PatientHandler,
	jwtSecret string,
	logger *zap.Logger,
) http.Handler {
	gin := newTestGinEngine(jwtSecret)

	staff := gin.Group("/staff")
	{
		staff.POST("/create", staffHandler.CreateStaff)
		staff.POST("/login", staffHandler.Login)
	}

	protected := gin.Group("")
	protected.Use(authMiddleware(jwtSecret))
	{
		patient := protected.Group("/patient")
		{
			patient.POST("/search", patientHandler.SearchPatients)
		}
	}

	return gin
}

// --- Staff Create Handler Tests ---

func TestHandlerCreateStaff_Success(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	mockStaffRepo.On("FindByUsername", "newuser").Return(nil, gorm.ErrRecordNotFound)
	mockStaffRepo.On("Create", mock.AnythingOfType("*models.Staff")).
		Run(func(args mock.Arguments) {
			s := args.Get(0).(*models.Staff)
			s.ID = uuid.New()
		}).
		Return(nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.CreateStaffRequest{
		Username: "newuser",
		Password: "password123",
		Hospital: "hospital-a",
	})

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp utils.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)

	mockStaffRepo.AssertExpectations(t)
}

func TestHandlerCreateStaff_InvalidBody(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerCreateStaff_MissingFields(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	// Missing password and hospital
	body, _ := json.Marshal(map[string]string{"username": "user"})

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerCreateStaff_DuplicateUsername(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	existingStaff := &models.Staff{
		ID:       uuid.New(),
		Username: "existinguser",
		Hospital: "hospital-a",
	}
	mockStaffRepo.On("FindByUsername", "existinguser").Return(existingStaff, nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.CreateStaffRequest{
		Username: "existinguser",
		Password: "password123",
		Hospital: "hospital-a",
	})

	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

// --- Staff Login Handler Tests ---

func TestHandlerLogin_Success(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	hashedPassword, _ := utils.HashPassword("password123")
	staff := &models.Staff{
		ID:           uuid.New(),
		Username:     "loginuser",
		PasswordHash: hashedPassword,
		Hospital:     "hospital-a",
	}
	mockStaffRepo.On("FindByUsername", "loginuser").Return(staff, nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.LoginRequest{
		Username: "loginuser",
		Password: "password123",
		Hospital: "hospital-a",
	})

	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["token"])
}

func TestHandlerLogin_WrongPassword(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	hashedPassword, _ := utils.HashPassword("correctpassword")
	staff := &models.Staff{
		ID:           uuid.New(),
		Username:     "loginuser2",
		PasswordHash: hashedPassword,
		Hospital:     "hospital-a",
	}
	mockStaffRepo.On("FindByUsername", "loginuser2").Return(staff, nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.LoginRequest{
		Username: "loginuser2",
		Password: "wrongpassword",
		Hospital: "hospital-a",
	})

	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandlerLogin_UserNotFound(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	mockStaffRepo.On("FindByUsername", "ghost").Return(nil, gorm.ErrRecordNotFound)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.LoginRequest{
		Username: "ghost",
		Password: "password123",
		Hospital: "hospital-a",
	})

	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandlerLogin_InvalidBody(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Patient Search Handler Tests ---

func TestHandlerSearchPatient_Unauthorized_NoToken(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.SearchPatientRequest{NationalID: "1234567890123"})

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandlerSearchPatient_Unauthorized_InvalidToken(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.SearchPatientRequest{NationalID: "1234567890123"})

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer invalid-token-here")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandlerSearchPatient_Success(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	staffID := uuid.New()
	hospital := "hospital-a"

	token, err := utils.GenerateToken(staffID.String(), hospital, testJWTSecret)
	assert.NoError(t, err)

	patientID := uuid.New()
	mockPatientRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital && params.NationalID == "1234567890123"
	})).Return([]models.Patient{
		{
			ID:          patientID,
			FirstNameTH: "สมชาย",
			LastNameTH:  "ใจดี",
			NationalID:  "1234567890123",
			Hospital:    hospital,
			PatientHN:   "HN0001",
		},
	}, int64(1), nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.SearchPatientRequest{
		NationalID: "1234567890123",
		Page:       1,
		Limit:      10,
	})

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp["success"].(bool))

	data := resp["data"].(map[string]interface{})
	patients := data["patients"].([]interface{})
	assert.Equal(t, 1, len(patients))

	firstPatient := patients[0].(map[string]interface{})
	assert.Equal(t, "สมชาย", firstPatient["first_name_th"])
	assert.Equal(t, hospital, firstPatient["hospital"])

	mockPatientRepo.AssertExpectations(t)
}

func TestHandlerSearchPatient_EmptyResult(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	staffID := uuid.New()
	hospital := "hospital-b"

	token, err := utils.GenerateToken(staffID.String(), hospital, testJWTSecret)
	assert.NoError(t, err)

	mockPatientRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital
	})).Return([]models.Patient{}, int64(0), nil)

	mockClient.On("SearchPatient", mock.Anything, "9999999999999").Return(nil, nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.SearchPatientRequest{
		NationalID: "9999999999999",
		Page:       1,
		Limit:      10,
	})

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)

	data := resp["data"].(map[string]interface{})
	patients := data["patients"].([]interface{})
	assert.Equal(t, 0, len(patients))
}

func TestHandlerSearchPatient_FetchesFromExternalAPI(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	staffID := uuid.New()
	hospital := "hospital-a"

	token, err := utils.GenerateToken(staffID.String(), hospital, testJWTSecret)
	assert.NoError(t, err)

	// No local results
	mockPatientRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital
	})).Return([]models.Patient{}, int64(0), nil)

	// External API returns a patient
	externalPatient := &client.ExternalPatient{
		FirstNameTH: "วิชัย",
		LastNameTH:  "สุขใจ",
		NationalID:  "5555555555555",
		PatientHN:   "HN9999",
		Gender:      "M",
	}
	mockClient.On("SearchPatient", mock.Anything, "5555555555555").Return(externalPatient, nil)
	mockPatientRepo.On("FindByNationalIDAndHospital", "5555555555555", hospital).Return(nil, gorm.ErrRecordNotFound)
	mockPatientRepo.On("Create", mock.AnythingOfType("*models.Patient")).
		Run(func(args mock.Arguments) {
			p := args.Get(0).(*models.Patient)
			p.ID = uuid.New()
		}).
		Return(nil)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	body, _ := json.Marshal(dto.SearchPatientRequest{
		NationalID: "5555555555555",
		Page:       1,
		Limit:      10,
	})

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)

	data := resp["data"].(map[string]interface{})
	patients := data["patients"].([]interface{})
	assert.Equal(t, 1, len(patients))
	assert.Equal(t, "วิชัย", patients[0].(map[string]interface{})["first_name_th"])

	mockPatientRepo.AssertExpectations(t)
	mockClient.AssertExpectations(t)
}

func TestHandlerSearchPatient_InvalidBody(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	staffID := uuid.New()
	token, _ := utils.GenerateToken(staffID.String(), "hospital-a", testJWTSecret)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	req := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader([]byte("bad json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Health Check Test ---

func TestHandlerHealthCheck(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

// --- Full Flow Integration Test ---
// Create staff -> Login -> Search patients

func TestHandlerFullFlow(t *testing.T) {
	mockStaffRepo := new(MockStaffRepository)
	mockPatientRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)

	staffID := uuid.New()
	hospital := "hospital-a"

	// Step 1: Create staff
	mockStaffRepo.On("FindByUsername", "flowuser").Return(nil, gorm.ErrRecordNotFound).Once()
	mockStaffRepo.On("Create", mock.AnythingOfType("*models.Staff")).
		Run(func(args mock.Arguments) {
			s := args.Get(0).(*models.Staff)
			s.ID = staffID
		}).
		Return(nil).Once()

	router := buildTestRouter(mockStaffRepo, mockPatientRepo, mockClient)

	// Create staff request
	createBody, _ := json.Marshal(dto.CreateStaffRequest{
		Username: "flowuser",
		Password: "password123",
		Hospital: hospital,
	})

	createReq := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	router.ServeHTTP(createW, createReq)

	assert.Equal(t, http.StatusCreated, createW.Code)

	// Step 2: Login
	hashedPassword, _ := utils.HashPassword("password123")
	loginStaff := &models.Staff{
		ID:           staffID,
		Username:     "flowuser",
		PasswordHash: hashedPassword,
		Hospital:     hospital,
	}
	mockStaffRepo.On("FindByUsername", "flowuser").Return(loginStaff, nil)

	loginBody, _ := json.Marshal(dto.LoginRequest{
		Username: "flowuser",
		Password: "password123",
		Hospital: hospital,
	})

	loginReq := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	router.ServeHTTP(loginW, loginReq)

	assert.Equal(t, http.StatusOK, loginW.Code)

	var loginResp map[string]interface{}
	json.Unmarshal(loginW.Body.Bytes(), &loginResp)
	token := loginResp["data"].(map[string]interface{})["token"].(string)
	assert.NotEmpty(t, token)

	// Step 3: Search patients using the token
	patientID := uuid.New()
	mockPatientRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital
	})).Return([]models.Patient{
		{
			ID:          patientID,
			FirstNameTH: "ทดสอบ",
			LastNameTH:  "ระบบ",
			NationalID:  "1111111111111",
			Hospital:    hospital,
		},
	}, int64(1), nil)

	searchBody, _ := json.Marshal(dto.SearchPatientRequest{
		NationalID: "1111111111111",
		Page:       1,
		Limit:      10,
	})

	searchReq := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(searchBody))
	searchReq.Header.Set("Content-Type", "application/json")
	searchReq.Header.Set("Authorization", "Bearer "+token)
	searchW := httptest.NewRecorder()
	router.ServeHTTP(searchW, searchReq)

	assert.Equal(t, http.StatusOK, searchW.Code)

	var searchResp map[string]interface{}
	json.Unmarshal(searchW.Body.Bytes(), &searchResp)
	data := searchResp["data"].(map[string]interface{})
	patients := data["patients"].([]interface{})
	assert.Equal(t, 1, len(patients))
	assert.Equal(t, "ทดสอบ", patients[0].(map[string]interface{})["first_name_th"])

	// Step 4: Search without token should fail
	searchReq2 := httptest.NewRequest(http.MethodPost, "/patient/search", bytes.NewReader(searchBody))
	searchReq2.Header.Set("Content-Type", "application/json")
	searchW2 := httptest.NewRecorder()
	router.ServeHTTP(searchW2, searchReq2)

	assert.Equal(t, http.StatusUnauthorized, searchW2.Code)

	mockStaffRepo.AssertExpectations(t)
	mockPatientRepo.AssertExpectations(t)
}

// Suppress unused import
var _ = context.Background
