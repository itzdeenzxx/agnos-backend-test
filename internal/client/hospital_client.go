package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"
)

type ExternalPatient struct {
	FirstNameTH  string `json:"first_name_th"`
	MiddleNameTH string `json:"middle_name_th"`
	LastNameTH   string `json:"last_name_th"`
	FirstNameEN  string `json:"first_name_en"`
	MiddleNameEN string `json:"middle_name_en"`
	LastNameEN   string `json:"last_name_en"`
	DateOfBirth  string `json:"date_of_birth"`
	PatientHN   string `json:"patient_hn"`
	NationalID  string `json:"national_id"`
	PassportID  string `json:"passport_id"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	Gender      string `json:"gender"`
}

type HospitalClient interface {
	SearchPatient(ctx context.Context, searchID string) (*ExternalPatient, error)
}

type hospitalClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

func NewHospitalClient(baseURL string, logger *zap.Logger) HospitalClient {
	return &hospitalClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

func (c *hospitalClient) SearchPatient(ctx context.Context, searchID string) (*ExternalPatient, error) {
	encodedID := url.PathEscape(searchID)
	requestURL := fmt.Sprintf("%s/patient/search/%s", c.baseURL, encodedID)

	c.logger.Info("Calling external hospital API",
		zap.String("url", requestURL),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("External API call failed", zap.Error(err))
		return nil, fmt.Errorf("external API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external API returned status %d", resp.StatusCode)
	}

	var patient ExternalPatient
	if err := json.NewDecoder(resp.Body).Decode(&patient); err != nil {
		return nil, fmt.Errorf("failed to decode external API response: %w", err)
	}

	c.logger.Info("External API call successful",
		zap.String("patient_hn", patient.PatientHN),
	)

	return &patient, nil
}
