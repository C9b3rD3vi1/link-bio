package services

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

/*
M-Pesa Integration for LinkBio.ke
=================================
This module handles STK Push payments for subscription upgrades.

Setup required:
1. Create Safaricom Developer Account: https://developer.safaricom.co.ke
2. Create an app and get Consumer Key & Secret
3. Set up callback URL (ngrok for testing)
4. Configure Business Shortcode and Passkey

Environment Variables:
- MpesaConsumerKey
- MpesaConsumerSecret  
- MpesaBusinessShortcode
- MpesaPasskey
- MpesaCallbackURL
- MpesaEnvironment (sandbox/live)
*/

type MpesaConfig struct {
	ConsumerKey       string
	ConsumerSecret    string
	BusinessShortcode string
	Passkey          string
	CallbackURL      string
	Environment      string // "sandbox" or "live"
}

type MpesaService struct {
	config MpesaConfig
	token   string
	tokenExpiry time.Time
}

// STK Push Request
type STKPushRequest struct {
	BusinessShortcode string `json:"BusinessShortcode"`
	Password          string `json:"Password"`
	Timestamp         string `json:"Timestamp"`
	TransactionType   string `json:"TransactionType"`
	Amount            string `json:"Amount"`
	PartyA            string `json:"PartyA"`
	PartyB            string `json:"PartyB"`
	PhoneNumber       string `json:"PhoneNumber"`
	CallBackURL       string `json:"CallBackURL"`
	AccountReference  string `json:"AccountReference"`
	TransactionDesc   string `json:"TransactionDesc"`
}

type STKPushResponse struct {
	MerchantRequestID   string `json:"MerchantRequestID"`
	CheckoutRequestID   string `json:"CheckoutRequestID"`
	ResponseCode        string `json:"ResponseCode"`
	ResponseDescription string `json:"ResponseDescription"`
	CustomerMessage     string `json:"CustomerMessage"`
}

// Callback Types
type CallbackMetadata struct {
	Item []struct {
		Name  string `json:"Name"`
		Value interface{} `json:"Value"`
	} `json:"Item"`
}

type MpesaCallback struct {
	EventType           string `json:"EventType"`
	EventTimestamp      string `json:"EventTimestamp"`
	CallbackMetadata    CallbackMetadata `json:"CallbackMetadata"`
}

type PaymentResult struct {
	Phone          string
	Amount         float64
	TransactionID  string
	TransactionTime time.Time
	Status         string
}

// NewMpesaService creates a new M-Pesa service instance
func NewMpesaService(config MpesaConfig) *MpesaService {
	env := config.Environment
	if env == "" {
		env = "sandbox"
	}
	config.Environment = env
	
	return &MpesaService{
		config: config,
	}
}

// GetAccessToken obtains OAuth access token
func (m *MpesaService) GetAccessToken() (string, error) {
	// Return cached token if still valid
	if m.token != "" && time.Now().Before(m.tokenExpiry) {
		return m.token, nil
	}

	// Determine API URL based on environment
	apiURL := "https://api.safaricom.co.ke"
	if m.config.Environment == "sandbox" {
		apiURL = "https://sandbox.safaricom.co.ke"
	}

	// Create credentials
	credentials := m.config.ConsumerKey + ":" + m.config.ConsumerSecret
	encodedCredentials := base64.StdEncoding.EncodeToString([]byte(credentials))

	// Make request
	url := apiURL + "/oauth/v1/generate?grant_type=client_credentials"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Basic "+encodedCredentials)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get access token: %s", resp.Status)
	}

	// Parse response
	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   string `json:"expires_in"`
	}

	err = json.NewDecoder(resp.Body).Decode(&tokenResponse)
	if err != nil {
		return "", err
	}

	// Cache token (subtract 1 minute for safety)
	m.token = tokenResponse.AccessToken
	m.tokenExpiry = time.Now().Add(60 * time.Second)

	return m.token, nil
}

// GeneratePassword generates M-Pesa API password
func (m *MpesaService) GeneratePassword() string {
	timestamp := time.Now().Format("20060102150405")
	str := m.config.BusinessShortcode + m.config.Passkey + timestamp
	
	hash := md5.Sum([]byte(str))
	return base64.StdEncoding.EncodeToString(hash[:])
}

// GetTimestamp returns formatted timestamp for M-Pesa
func (m *MpesaService) GetTimestamp() string {
	return time.Now().Format("20060102150405")
}

// InitiateSTKPush initiates an STK Push payment request
func (m *MpesaService) InitiateSTKPush(phoneNumber, amount, accountReference, transactionDesc string) (*STKPushResponse, error) {
	// Get access token
	token, err := m.GetAccessToken()
	if err != nil {
		return nil, err
	}

	// Clean phone number (remove +254, leading 0)
	phoneNumber = strings.ReplaceAll(phoneNumber, "+254", "254")
	if strings.HasPrefix(phoneNumber, "0") {
		phoneNumber = "254" + phoneNumber[1:]
	}

	// Determine API URL
	apiURL := "https://api.safaricom.co.ke"
	if m.config.Environment == "sandbox" {
		apiURL = "https://sandbox.safaricom.co.ke"
	}

	// Build request
	stkRequest := STKPushRequest{
		BusinessShortcode: m.config.BusinessShortcode,
		Password:          m.GeneratePassword(),
		Timestamp:         m.GetTimestamp(),
		TransactionType:   "CustomerPayBillOnline",
		Amount:            amount,
		PartyA:            phoneNumber,
		PartyB:            m.config.BusinessShortcode,
		PhoneNumber:       phoneNumber,
		CallBackURL:       m.config.CallbackURL,
		AccountReference:  accountReference,
		TransactionDesc:   transactionDesc,
	}

	jsonData, err := json.Marshal(stkRequest)
	if err != nil {
		return nil, err
	}

	url := apiURL + "/mpesa/stkpush/v1/processrequest"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("STK Push failed: %s - %s", resp.Status, string(body))
	}

	var stkResponse STKPushResponse
	err = json.Unmarshal(body, &stkResponse)
	if err != nil {
		return nil, err
	}

	return &stkResponse, nil
}

// ParseCallback parses the M-Pesa callback data
func (m *MpesaService) ParseCallback(callbackData []byte) (*PaymentResult, error) {
	var callback MpesaCallback
	err := json.Unmarshal(callbackData, &callback)
	if err != nil {
		return nil, err
	}

	result := &PaymentResult{}

	// Extract values from callback metadata
	for _, item := range callback.CallbackMetadata.Item {
		switch item.Name {
		case "PhoneNumber":
			if v, ok := item.Value.(string); ok {
				result.Phone = v
			}
		case "Amount":
			if v, ok := item.Value.(float64); ok {
				result.Amount = v
			}
		case "MpesaReceiptNumber":
			if v, ok := item.Value.(string); ok {
				result.TransactionID = v
			}
		case "TransactionDate":
			if v, ok := item.Value.(string); ok {
				// Parse M-Pesa date format: 20240101120000
				layout := "20060102150405"
				if t, err := time.Parse(layout, v); err == nil {
					result.TransactionTime = t
				}
			}
		}
	}

	result.Status = "Success"

	return result, nil
}

// CheckSTKStatus checks the status of an STK Push request
func (m *MpesaService) CheckSTKStatus(checkoutRequestID string) (*STKPushResponse, error) {
	token, err := m.GetAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := "https://api.safaricom.co.ke"
	if m.config.Environment == "sandbox" {
		apiURL = "https://sandbox.safaricom.co.ke"
	}

	// Build request
	type QueryRequest struct {
		BusinessShortcode string `json:"BusinessShortcode"`
		CheckoutRequestID string `json:"CheckoutRequestID"`
		Timestamp         string `json:"Timestamp"`
		Password          string `json:"Password"`
	}

	queryReq := QueryRequest{
		BusinessShortcode: m.config.BusinessShortcode,
		CheckoutRequestID: checkoutRequestID,
		Timestamp:         m.GetTimestamp(),
		Password:          m.GeneratePassword(),
	}

	jsonData, _ := json.Marshal(queryReq)

	url := apiURL + "/mpesa/stkpushquery/v1/query"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var stkResponse STKPushResponse
	err = json.NewDecoder(resp.Body).Decode(&stkResponse)
	if err != nil {
		return nil, err
	}

	return &stkResponse, nil
}
