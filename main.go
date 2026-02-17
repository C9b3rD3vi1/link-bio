package main

import (
	"log"
	"net/http"

	"link-bio/handlers"
	"link-bio/models"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func main() {
	// Initialize database
	var err error
	models.DB, err = models.InitDB("linkbio.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer models.DB.Close()

	// Initialize PesaPal
	handlers.InitPesaPal()

	// Setup router
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")

	// Serve static files
	r.Static("/static", "./static")

	// Public routes
	r.GET("/", func(c *gin.Context) {
		var isLoggedIn bool
		var userID int64
		
		sessionToken, err := c.Cookie("session")
		if err == nil && sessionToken != "" {
			user, err := models.ValidateSession(models.DB, sessionToken)
			if err == nil && user != nil {
				isLoggedIn = true
				userID = user.ID
			}
		}
		
		// Load testimonials for server-side rendering
		testimonials, _ := models.GetApprovedTestimonials(models.DB)
		
		c.HTML(http.StatusOK, "index.html", gin.H{
			"isLoggedIn":   isLoggedIn,
			"userID":       userID,
			"Testimonials": testimonials,
		})
	})

	r.GET("/register", handlers.Register)
	r.POST("/register", handlers.HandleRegister)

	r.GET("/login", handlers.Login)
	r.POST("/login", handlers.HandleLogin)

	r.GET("/logout", handlers.Logout)

	// Payment routes
	r.GET("/pricing", handlers.Pricing)
	r.GET("/upgrade", handlers.AuthRequired(), handlers.Upgrade)

	// Testimonials page (public with login check)
	r.GET("/testimonials", handlers.TestimonialsPageHandler)
	r.POST("/testimonials/submit", handlers.TestimonialsSubmitHandler)

	// Public profile page
	r.GET("/:username", handlers.ViewProfile)

	// Track link click
	r.GET("/track/:id", handlers.TrackLink)

	// Protected dashboard routes
	dashboard := r.Group("/dashboard")
	dashboard.Use(handlers.AuthRequired())
	{
		// Redirect /dashboard to /dashboard/
		r.GET("/dashboard", func(c *gin.Context) {
			c.Redirect(http.StatusFound, "/dashboard/")
		})
		
		dashboard.GET("/", handlers.Dashboard)
		dashboard.GET("/profile", handlers.EditProfile)
		dashboard.POST("/profile", handlers.UpdateProfile)
		dashboard.POST("/avatar", handlers.UploadAvatar)
		dashboard.GET("/links", handlers.ManageLinks)
		dashboard.POST("/links", handlers.CreateLink)
		dashboard.POST("/links/order", handlers.UpdateLinkOrder)
		dashboard.POST("/links/:id/delete", handlers.DeleteLink)
		dashboard.POST("/links/:id/toggle", handlers.ToggleLink)
		dashboard.GET("/analytics", handlers.GetAnalytics)
		dashboard.GET("/analytics/enhanced", handlers.GetEnhancedAnalytics)
		dashboard.POST("/delete-account", handlers.DeleteAccount)
		
		// Theme routes
		dashboard.GET("/themes", handlers.ThemesPage)
		dashboard.POST("/themes", handlers.ApplyTheme)
		
		// Custom domain routes
		dashboard.GET("/domains", handlers.GetCustomDomains)
		dashboard.POST("/domains", handlers.AddCustomDomain)
		dashboard.POST("/domains/:id/delete", handlers.DeleteCustomDomain)
		
		// WhatsApp notification
		dashboard.POST("/whatsapp", handlers.SaveWhatsAppNumber)
		dashboard.POST("/whatsapp/send", handlers.SendWhatsAppNotification)
		
		// Email verification
		dashboard.POST("/verify-email", handlers.SendVerificationEmail)
		
		// Testimonial routes
		dashboard.GET("/testimonials/submit", handlers.TestimonialsPageHandler)
		dashboard.POST("/testimonials/submit", handlers.TestimonialsSubmitHandler)
		dashboard.GET("/testimonials", handlers.ManageTestimonials)
		dashboard.POST("/testimonials/:id/approve", handlers.ApproveTestimonial)
		dashboard.POST("/testimonials/:id/delete", handlers.DeleteTestimonialHandler)
		
		// Payment routes
		dashboard.POST("/pay", handlers.InitiatePayment)
		dashboard.GET("/payments", handlers.GetPayments)
		// dashboard.POST("/simulate-payment", handlers.SimulatePayment) // Disabled - requires real payment
	}

	// Email verification (public)
	r.GET("/verify", handlers.VerifyEmail)

	// Theme CSS (public)
	r.GET("/theme/:username.css", handlers.GetUserTheme)

	// Public API for testimonials
	r.GET("/api/testimonials", handlers.GetTestimonialsAPI)

	// M-Pesa/PesaPal callback (webhook - no auth required)
	r.POST("/mpesa/callback", handlers.MpesaCallback)
	r.POST("/pesapal/callback", handlers.PesaPalCallback)
	r.GET("/payment/status", handlers.CheckPaymentStatus)

	log.Println("Server starting on :8080")
	log.Println("Visit http://localhost:8080")
	r.Run(":8080")
}
