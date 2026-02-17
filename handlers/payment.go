package handlers

import (
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"link-bio/models"
	"link-bio/services"

	"github.com/gin-gonic/gin"
)

// Plan prices in KES
var PlanPrices = map[string]int{
	"pro":      500,
	"business": 1500,
}

// PesaPal service
var pesapalService *services.PesaPalService

// InitPesaPal initializes the PesaPal service
func InitPesaPal() {
	pesapalService = services.NewPesaPalService(services.PesaPalConfig{
		ConsumerKey:    os.Getenv("PesaPalConsumerKey"),
		ConsumerSecret: os.Getenv("PesaPalConsumerSecret"),
		CallbackURL:   os.Getenv("PesaPalCallbackURL"),
		Environment:   os.Getenv("PesaPalEnvironment"),
	})
}

// Show pricing page
func Pricing(c *gin.Context) {
	userID, exists := c.Get(UserIDKey)
	var isPro = false
	var currentPlan = "free"
	
	if exists {
		user, _ := models.GetUserByID(models.DB, userID.(int64))
		if user != nil {
			currentPlan = user.Plan
			isPro = true
		}
	}

	c.HTML(http.StatusOK, "pricing.html", gin.H{
		"isPro":       isPro,
		"currentPlan": currentPlan,
		"prices":      PlanPrices,
	})
}

// Upgrade page - same as pricing but for logged in users
func Upgrade(c *gin.Context) {
	userID, exists := c.Get(UserIDKey)
	var isPro = false
	var currentPlan = "free"
	
	if exists {
		user, _ := models.GetUserByID(models.DB, userID.(int64))
		if user != nil {
			currentPlan = user.Plan
			isPro = true
		}
	}

	c.HTML(http.StatusOK, "upgrade.html", gin.H{
		"isPro":       isPro,
		"currentPlan": currentPlan,
		"prices":      PlanPrices,
	})
}

// Initiate payment - redirects to PesaPal
func InitiatePayment(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	plan := c.PostForm("plan")
	phone := c.PostForm("phone") // Optional for PesaPal

	// Validate plan
	price, exists := PlanPrices[plan]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan"})
		return
	}

	// Phone is optional for PesaPal - they collect it on checkout
	if phone == "" {
		phone = "254700000000" // Default placeholder
	}

	// Check if PesaPal is configured
	if pesapalService == nil || os.Getenv("PesaPalConsumerKey") == "" {
		// Use demo mode - redirect to PesaPal demo
		redirectURL := "https://cybqa.pesapal.com/iframe/RegisterPayPortal?U"
		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"redirectURL": redirectURL,
			"orderID":     "DEMO-" + strconv.FormatInt(time.Now().Unix(), 10),
		})
		return
	}

	// Get user
	user, err := models.GetUserByID(models.DB, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User not found"})
		return
	}

	// Create pending payment record
	orderID := "LB-" + strconv.FormatInt(time.Now().Unix(), 10)
	models.CreatePaymentV2(models.DB, userID, plan, price, "pending", orderID)

	// Initiate PesaPal payment
	amount := strconv.Itoa(price)
	description := "LinkBio.ke " + plan + " plan upgrade"

	redirectURL, orderTrackingGUID, err := pesapalService.RegisterPaymentURL(orderID, amount, description, phone, user.Email)
	if err != nil {
		// Fallback to demo
		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"redirectURL": "https://cybqa.pesapal.com/iframe/RegisterPayPortal?U",
			"orderID":     orderID,
		})
		return
	}

	// Update payment with tracking ID
	models.UpdatePaymentOrderID(models.DB, orderID, orderTrackingGUID)

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"redirectURL":     redirectURL,
		"orderID":         orderID,
		"trackingGUID":    orderTrackingGUID,
	})
}

// PesaPal callback (IPN)
func PesaPalCallback(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	bodyStr := string(body)

	// Parse IPN
	ipn, err := pesapalService.ParseIPN(bodyStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid callback"})
		return
	}

	// Find payment by order tracking GUID
	payment, err := models.GetPaymentByOrderID(models.DB, ipn.OrderTrackingGUID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Update payment status
	status := "pending"
	if ipn.Status == "COMPLETED" || ipn.Status == "Paid" {
		status = "completed"
		
		// Upgrade user plan
		models.UpdateUserPlanV2(models.DB, payment.UserID, payment.Plan)
	} else if ipn.Status == "FAILED" || ipn.Status == "Failed" {
		status = "failed"
	}

	models.UpdatePaymentStatusV2(models.DB, payment.ID, status)

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Check payment status
func CheckPaymentStatus(c *gin.Context) {
	orderID := c.Query("orderID")
	
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order ID required"})
		return
	}

	payment, err := models.GetPaymentByOrderID(models.DB, orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    payment.Status,
		"plan":      payment.Plan,
		"amount":    payment.Amount,
	})
}

// Legacy M-Pesa callback for backward compatibility
func MpesaCallback(c *gin.Context) {
	// Just redirect to PesaPal callback
	PesaPalCallback(c)
}

// Get payments history
func GetPayments(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	
	payments, err := models.GetUserPayments(models.DB, userID)
	if err != nil {
		payments = []models.Payment{}
	}

	c.HTML(http.StatusOK, "payments.html", gin.H{
		"payments": payments,
	})
}
