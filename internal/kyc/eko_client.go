package kyc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type EkoClient struct {
	DeveloperKey string
	SecretKey    string
	BaseURL      string
}

func NewEkoClient(devKey, secKey, baseURL string) *EkoClient {
	return &EkoClient{
		DeveloperKey: devKey,
		SecretKey:    secKey,
		BaseURL:      baseURL,
	}
}

func (c *EkoClient) VerifyAadhaar(aadhaar, name, dob, otp, otpRefID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/ekoapi/v1/aadhaar/verify", c.BaseURL)
	payload := map[string]interface{}{
		"aadhaar":    aadhaar,
		"name":       name,
		"dob":        dob,
		"otp":        otp,
		"otp_ref_id": otpRefID,
	}
	return c.makeRequest(url, payload)
}

func (c *EkoClient) VerifyPAN(pan, name string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/ekoapi/v1/pan/verify", c.BaseURL)
	payload := map[string]interface{}{
		"pan":  pan,
		"name": name,
	}
	return c.makeRequest(url, payload)
}

func (c *EkoClient) VerifyBank(accNum, ifsc, name string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/ekoapi/v2/banks/id_type::id/accounts/acc_num", c.BaseURL)
	payload := map[string]interface{}{
		"acc_num": accNum,
		"ifsc":    ifsc,
		"name":    name,
	}
	return c.makeRequest(url, payload)
}

func (c *EkoClient) makeRequest(url string, payload map[string]interface{}) (map[string]interface{}, error) {
	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("developer_key", c.DeveloperKey)
	req.Header.Set("secret-key", c.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result, nil
}
