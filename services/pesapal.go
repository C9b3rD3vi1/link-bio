package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type PesaPalConfig struct {
	ConsumerKey    string
	ConsumerSecret string
	CallbackURL    string
	Environment    string // "live" or "sandbox"
}

type PesaPalService struct {
	config      PesaPalConfig
	baseURL     string
	token       string
	tokenExpiry time.Time
}

type PesaPalTokenResponse struct {
	Token      string `json:"token"`
	ExpiryIn   string `json:"expiry_in"`
	Errors     []PesaPalError `json:"errors"`
}

type PesaPalError struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
}

type PesaPalRegisterURLRequest struct {
	URLKnown               bool   `json:"URLKnown"`
	VerificationURL        string `json:"VerificationURL"`
	Payment                PesaPalPayment `json:"Payment"`
	ApplicationName        string `json:"ApplicationName"`
	IPNNotificationType    string `json:"IPNNotificationType"`
}

type PesaPalPayment struct {
	Amount              string `json:"Amount"`
	Currency            string `json:"Currency"`
	Description         string `json:"Description"`
	Type                string `json:"Type"`
	SubType             string `json:"SubType"`
	Reference           string `json:"Reference"`
	MerchantReference   string `json:"MerchantReference"`
	PayingParty         PesaPalPayingParty `json:"PayingParty"`
}

type PesaPalPayingParty struct {
	MerchantAccount string `json:"MerchantAccount"`
}

type PesaPalRegisterURLResponse struct {
	OrderTrackingGUID  string `json:"OrderTrackingGUID"`
	MerchantReference  string `json:"MerchantReference"`
	RedirectURL        string `json:"RedirectURL"`
	CompleteRequestURL string `json:"CompleteRequestURL"`
	StatusCode         string `json:"StatusCode"`
	Status             string `json:"Status"`
	Errors             []PesaPalError `json:"errors"`
}

type PesaPalIPNRequest struct {
	OrderTrackingGUID      string `json:"OrderTrackingGUID"`
	OrderNotificationType  string `json:"OrderNotificationType"`
	PaymentMethod          string `json:"PaymentMethod"`
	Amount                 string `json:"Amount"`
	Currency               string `json:"Currency"`
	Reference             string `json:"Reference"`
	MerchantReference     string `json:"MerchantReference"`
	Status                 string `json:"Status"`
	PaymentStatusDesc      string `json:"PaymentStatusDescription"`
}

func NewPesaPalService(config PesaPalConfig) *PesaPalService {
	baseURL := "https://pay.pesapal.com"
	if config.Environment == "sandbox" || config.Environment == "demo" {
		baseURL = "https://cybqa.pesapal.com"
	}
	
	return &PesaPalService{
		config:  config,
		baseURL: baseURL,
	}
}

func (p *PesaPalService) getToken() (string, error) {
	if p.token != "" && time.Now().Before(p.tokenExpiry) {
		return p.token, nil
	}

	url := p.baseURL + "/api/Auth/RequestToken"
	
	data := map[string]string{
		"consumer_key": p.config.ConsumerKey,
		"consumer_secret": p.config.ConsumerSecret,
	}
	
	jsonData, _ := json.Marshal(data)
	
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	var tokenResp PesaPalTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}
	
	if len(tokenResp.Errors) > 0 {
		return "", fmt.Errorf("PesaPal error: %s", tokenResp.Errors[0].Value)
	}
	
	p.token = tokenResp.Token
	// Parse expiry (format: "Wed Jan 01 2025 00:00:00 GMT+0300")
	expiry, _ := time.Parse("Mon Jan 02 2006 15:04:05 -0700", tokenResp.ExpiryIn)
	if expiry.IsZero() {
		p.tokenExpiry = time.Now().Add(5 * time.Minute)
	} else {
		p.tokenExpiry = expiry
	}
	
	return p.token, nil
}

func (p *PesaPalService) RegisterPaymentURL(orderID, amount, description, phone, email string) (string, string, error) {
	token, err := p.getToken()
	if err != nil {
		return "", "", err
	}

	url := p.baseURL + "/api/PostPaymentOrderRequest"
	
	merchantRef := fmt.Sprintf("LINKBIO-%d-%s", time.Now().Unix(), orderID)
	
	payment := PesaPalPayment{
		Amount:            amount,
		Currency:          "KES",
		Description:       description,
		Type:              "MOBILEMONEY",
		SubType:          "MPESA",
		Reference:         orderID,
		MerchantReference: merchantRef,
		PayingParty: PesaPalPayingParty{
			MerchantAccount: p.config.ConsumerKey,
		},
	}
	
	ipnURL := p.config.CallbackURL
	if ipnURL == "" {
		ipnURL = "https://linkbio.ke/mpesa/callback"
	}
	
	request := PesaPalRegisterURLRequest{
		URLKnown:               true,
		VerificationURL:        ipnURL,
		Payment:                payment,
		ApplicationName:        "LinkBio.ke",
		IPNNotificationType:    "POST",
	}
	
	jsonData, _ := json.Marshal(request)
	
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", "", err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	var regResp PesaPalRegisterURLResponse
	if err := json.Unmarshal(body, &regResp); err != nil {
		return "", "", err
	}
	
	if len(regResp.Errors) > 0 {
		return "", "", fmt.Errorf("PesaPal error: %s", regResp.Errors[0].Value)
	}
	
	return regResp.RedirectURL, regResp.OrderTrackingGUID, nil
}

func (p *PesaPalService) ParseIPN(body string) (*PesaPalIPNRequest, error) {
	var ipn PesaPalIPNRequest
	if err := json.Unmarshal([]byte(body), &ipn); err != nil {
		return nil, err
	}
	return &ipn, nil
}

func (p *PesaPalService) GetPaymentStatus(orderTrackingGUID string) (string, error) {
	token, err := p.getToken()
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/api/QueryPaymentDetails?orderTrackingGUID=%s", p.baseURL, orderTrackingGUID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	
	// Parse response - status is in the response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	
	if status, ok := result["payment_status_description"].(string); ok {
		return status, nil
	}
	
	return "", nil
}

// IsConfigured checks if PesaPal is properly configured
func (p *PesaPalService) IsConfigured() bool {
	return p.config.ConsumerKey != "" && p.config.ConsumerSecret != ""
}
