package handlers

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"link-bio/models"

	"github.com/gin-gonic/gin"
)

// Pre-built themes
var Themes = map[string]map[string]string{
	"default": {
		"name":        "Default",
		"background":   "#ffffff",
		"cardBg":      "#ffffff",
		"textColor":   "#1e293b",
		"accentColor": "#6366f1",
	},
	"ocean": {
		"name":        "Ocean",
		"background":   "linear-gradient(135deg, #0f172a 0%, #1e3a5f 100%)",
		"cardBg":      "rgba(255,255,255,0.1)",
		"textColor":   "#f1f5f9",
		"accentColor": "#06b6d4",
	},
	"sunset": {
		"name":        "Sunset",
		"background":   "linear-gradient(135deg, #7c3aed 0%, #db2777 100%)",
		"cardBg":      "rgba(255,255,255,0.15)",
		"textColor":   "#ffffff",
		"accentColor": "#fbbf24",
	},
	"forest": {
		"name":        "Forest",
		"background":   "linear-gradient(135deg, #14532d 0%, #166534 100%)",
		"cardBg":      "rgba(255,255,255,0.1)",
		"textColor":   "#ecfccb",
		"accentColor": "#22c55e",
	},
	"midnight": {
		"name":        "Midnight",
		"background":   "#0f172a",
		"cardBg":      "#1e293b",
		"textColor":   "#e2e8f0",
		"accentColor": "#8b5cf6",
	},
	"rose": {
		"name":        "Rose",
		"background":   "linear-gradient(135deg, #881337 0%, #be123c 100%)",
		"cardBg":      "rgba(255,255,255,0.1)",
		"textColor":   "#ffe4e6",
		"accentColor": "#fb7185",
	},
	"gold": {
		"name":        "Gold",
		"background":   "linear-gradient(135deg, #78350f 0%, #b45309 100%)",
		"cardBg":      "rgba(255,255,255,0.1)",
		"textColor":   "#fef3c7",
		"accentColor": "#f59e0b",
	},
	"kenya": {
		"name":        "Kenya Pride",
		"background":   "linear-gradient(135deg, #000000 0%, #000000 40%, #bb0000 60%, #000000 100%)",
		"cardBg":      "rgba(255,255,255,0.1)",
		"textColor":   "#ffffff",
		"accentColor": "#bb0000",
	},
}

// Show themes page
func ThemesPage(c *gin.Context) {
	userID, _ := c.Get(UserIDKey)
	user, _ := models.GetUserByID(models.DB, userID.(int64))
	
	currentTheme := "default"
	if user != nil && user.Theme != "" {
		currentTheme = user.Theme
	}

	c.HTML(http.StatusOK, "themes.html", gin.H{
		"themes":       Themes,
		"currentTheme": currentTheme,
	})
}

// Apply theme
func ApplyTheme(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	theme := c.PostForm("theme")

	// Validate theme exists
	if _, ok := Themes[theme]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid theme"})
		return
	}

	err := models.UpdateUserTheme(models.DB, userID, theme)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to apply theme"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"theme":   theme,
	})
}

// Get user's theme CSS
func GetUserTheme(c *gin.Context) {
	username := c.Param("username")
	user, err := models.GetUserByUsername(models.DB, username)
	if err != nil {
		c.String(404, "User not found")
		return
	}

	themeName := "default"
	if user.Theme != "" {
		themeName = user.Theme
	}

	theme, ok := Themes[themeName]
	if !ok {
		theme = Themes["default"]
	}

	// Generate CSS
	css := fmt.Sprintf(`
		:root {
			--bg: %s;
			--card-bg: %s;
			--text: %s;
			--accent: %s;
		}
		body {
			background: %s;
			color: %s;
		}
		.link {
			background: %s;
			color: %s;
		}
	`, 
		theme["background"], theme["cardBg"], theme["textColor"], theme["accentColor"],
		theme["background"], theme["textColor"],
		theme["cardBg"], theme["textColor"],
	)

	c.Header("Content-Type", "text/css")
	c.String(200, css)
}

// Record click event with more details
func RecordClickEvent(linkID int64, ipAddress, userAgent, referrer string) {
	// Determine country/city from IP (simplified - in production use MaxMind GeoIP)
	country := "KE" // Default to Kenya
	city := "Nairobi"

	models.CreateClickEvent(models.DB, linkID, ipAddress, userAgent, referrer, country, city)
}

// Get enhanced analytics
func GetEnhancedAnalytics(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)

	// Get links
	links, _ := models.GetLinksByUserID(models.DB, userID)

	// Get click events
	events, _ := models.GetClickEventsDetailed(models.DB, userID)

	// Calculate stats
	totalClicks := 0
	clicksByLink := make(map[int64]int)
	clicksByDay := make(map[string]int)
	clicksByCountry := make(map[string]int)
	clicksByDevice := make(map[string]int)

	for _, event := range events {
		totalClicks++
		clicksByLink[event.LinkID]++
		
		// By day
		day := event.ClickedAt.Format("2006-01-02")
		clicksByDay[day]++
		
		// By country
		clicksByCountry[event.Country]++
		
		// By device (simplified)
		device := "Desktop"
		if isMobileUserAgent(event.UserAgent) {
			device = "Mobile"
		}
		clicksByDevice[device]++
	}

	c.JSON(http.StatusOK, gin.H{
		"total_clicks":    totalClicks,
		"links":           links,
		"clicks_by_link":  clicksByLink,
		"clicks_by_day":   clicksByDay,
		"clicks_by_country": clicksByCountry,
		"clicks_by_device": clicksByDevice,
		"recent_events":   len(events),
	})
}

func isMobileUserAgent(ua string) bool {
	mobileAgents := []string{"mobile", "android", "iphone", "ipad", "tablet"}
	uaLower := toLower(ua)
	for _, agent := range mobileAgents {
		if contains(uaLower, agent) {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Custom domain handlers
func AddCustomDomain(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	domain := c.PostForm("domain")

	if domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Domain required"})
		return
	}

	// Basic domain validation
	if !isValidDomain(domain) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid domain format"})
		return
	}

	_, err := models.AddUserDomain(models.DB, userID, domain)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Domain already in use or error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"domain":  domain,
		"message": "Domain added. Update your DNS CNAME record to point to this server.",
	})
}

func isValidDomain(domain string) bool {
	// Basic validation
	if len(domain) < 3 || len(domain) > 253 {
		return false
	}
	// Check for valid characters
	for _, c := range domain {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func GetCustomDomains(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	
	domains, _ := models.GetUserDomains(models.DB, userID)
	
	c.JSON(http.StatusOK, gin.H{
		"domains": domains,
	})
}

func DeleteCustomDomain(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	domainID := c.Param("id")
	
	domainIDInt, err := parseInt(domainID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid domain ID"})
		return
	}
	
	err = models.DeleteUserDomain(models.DB, domainIDInt, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete domain"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func parseInt(s string) (int64, error) {
	var result int64
	negative := false
	
	i := 0
	if len(s) > 0 && s[0] == '-' {
		negative = true
		i = 1
	}
	
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid number")
		}
		result = result*10 + int64(s[i]-'0')
	}
	
	if negative {
		result = -result
	}
	
	return result, nil
}

// Email verification
func SendVerificationEmail(c *gin.Context) {
	userID, _ := c.Get(UserIDKey)
	user, _ := models.GetUserByID(models.DB, userID.(int64))
	
	if user == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User not found"})
		return
	}
	
	if user.EmailVerified {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email already verified"})
		return
	}
	
	// Generate verification token
	token := generateRandomString(32)
	
	// Save token
	expiresAt := time.Now().Add(24 * time.Hour)
	models.CreateVerificationToken(models.DB, user.ID, token, expiresAt)
	
	// In production, send email here
	// For now, return the link (development only)
	verificationLink := fmt.Sprintf("/verify?token=%s", token)
	
	c.JSON(http.StatusOK, gin.H{
		"success":          true,
		"verification_link": verificationLink, // Remove in production
		"message":         "Verification email sent!",
	})
}

func VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	
	if token == "" {
		c.HTML(http.StatusOK, "verify.html", gin.H{"error": "Invalid token"})
		return
	}
	
	user, err := models.VerifyEmailToken(models.DB, token)
	if err != nil {
		c.HTML(http.StatusOK, "verify.html", gin.H{"error": "Invalid or expired token"})
		return
	}
	
	// Mark email as verified
	models.MarkEmailVerified(models.DB, user.ID)
	
	c.HTML(http.StatusOK, "verify.html", gin.H{"success": true, "email": user.Email})
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// WhatsApp notification handlers
func SendWhatsAppNotification(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	
	// Get user's WhatsApp number
	user, _ := models.GetUserByID(models.DB, userID)
	if user == nil || user.WhatsApp == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "WhatsApp number not set"})
		return
	}
	
	message := c.PostForm("message")
	if message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Message required"})
		return
	}
	
	// In production, integrate with WhatsApp Business API
	// For now, just log
	fmt.Printf("WhatsApp notification to %s: %s\n", user.WhatsApp, message)
	
	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Notification sent!",
	})
}

func SaveWhatsAppNumber(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	whatsapp := c.PostForm("whatsapp")
	
	err := models.SaveUserWhatsApp(models.DB, userID, whatsapp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save WhatsApp number"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Upload avatar image (moved from auth.go)
func UploadAvatar(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}
	defer file.Close()

	allowedTypes := map[string]bool{
		"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
	}
	contentType := header.Header.Get("Content-Type")
	if !allowedTypes[contentType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only JPG, PNG, GIF, WebP allowed"})
		return
	}

	if header.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size must be < 5MB"})
		return
	}

	uploadDir := "./static/uploads"
	os.MkdirAll(uploadDir, 0755)

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("avatar_%d_%d%s", userID, time.Now().Unix(), ext)
	filePath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	avatarURL := "/static/uploads/" + filename
	models.UpdateUserAvatar(models.DB, userID, avatarURL)

	c.JSON(http.StatusOK, gin.H{"success": true, "avatar_url": avatarURL})
}

// Update link order (moved from auth.go)
func UpdateLinkOrder(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	var payload struct {
		Links []struct {
			ID    int64 `json:"id"`
			Order int64 `json:"order"`
		} `json:"links"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	for _, link := range payload.Links {
		models.UpdateLinkOrder(models.DB, link.ID, userID, link.Order)
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Toggle link (moved from auth.go)
func ToggleLink(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	linkID := c.Param("id")
	linkIDInt, _ := strconv.ParseInt(linkID, 10, 64)
	models.ToggleLinkActive(models.DB, linkIDInt, userID)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Get analytics (moved from auth.go)
func GetAnalytics(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	links, _ := models.GetLinksByUserID(models.DB, userID)
	totalClicks := 0
	for _, l := range links { totalClicks += l.Clicks }
	c.JSON(http.StatusOK, gin.H{"total_clicks": totalClicks, "total_links": len(links)})
}

// Delete account (moved from auth.go)
func DeleteAccount(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	models.DeleteUser(models.DB, userID)
	sessionToken, _ := c.Cookie("session")
	if sessionToken != "" { models.DeleteSession(models.DB, sessionToken) }
	c.SetCookie("session", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Testimonial handlers
func TestimonialsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "testimonials.html", nil)
}

func SubmitTestimonial(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	name := c.PostForm("name")
	role := c.PostForm("role")
	location := c.PostForm("location")
	content := c.PostForm("content")
	rating := 5 // Default

	ratingStr := c.PostForm("rating")
	if ratingStr != "" {
		if r, err := strconv.Atoi(ratingStr); err == nil && r >= 1 && r <= 5 {
			rating = r
		}
	}

	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Testimonial content is required"})
		return
	}

	_, err := models.CreateTestimonial(models.DB, userID, name, role, location, content, rating)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit testimonial"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Thank you! Your testimonial has been submitted and will be reviewed soon.",
	})
}

func GetTestimonialsAPI(c *gin.Context) {
	testimonials, err := models.GetApprovedTestimonials(models.DB)
	if err != nil {
		testimonials = []models.Testimonial{}
	}

	c.JSON(http.StatusOK, gin.H{
		"testimonials": testimonials,
	})
}

func ManageTestimonials(c *gin.Context) {
	_ = c.GetInt64(UserIDKey) // Get user ID (for future admin check)
	
	testimonials, _ := models.GetAllTestimonials(models.DB)
	
	c.HTML(http.StatusOK, "manage_testimonials.html", gin.H{
		"testimonials": testimonials,
	})
}

func ApproveTestimonial(c *gin.Context) {
	testimonialID := c.Param("id")
	id, _ := strconv.ParseInt(testimonialID, 10, 64)
	
	models.ApproveTestimonial(models.DB, id)
	
	c.Redirect(http.StatusFound, "/dashboard/testimonials")
}

func DeleteTestimonialHandler(c *gin.Context) {
	testimonialID := c.Param("id")
	id, _ := strconv.ParseInt(testimonialID, 10, 64)
	
	models.DeleteTestimonial(models.DB, id)
	
	c.Redirect(http.StatusFound, "/dashboard/testimonials")
}

// TestimonialsPageHandler displays the testimonials page
func TestimonialsPageHandler(c *gin.Context) {
	var isLoggedIn bool
	var userID int64
	var userName string

	sessionToken, _ := c.Cookie("session")
	if sessionToken != "" {
		user, err := models.ValidateSession(models.DB, sessionToken)
		if err == nil && user != nil {
			isLoggedIn = true
			userID = user.ID
			userName = user.DisplayName
		}
	}

	testimonials, _ := models.GetApprovedTestimonials(models.DB)

	c.HTML(http.StatusOK, "testimonials_page.html", gin.H{
		"isLoggedIn": isLoggedIn,
		"userID":     userID,
		"UserName":   userName,
		"Testimonials": testimonials,
	})
}

// TestimonialsSubmitHandler handles form submission
func TestimonialsSubmitHandler(c *gin.Context) {
	sessionToken, _ := c.Cookie("session")
	if sessionToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login first"})
		return
	}

	user, err := models.ValidateSession(models.DB, sessionToken)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Please login first"})
		return
	}

	name := c.PostForm("name")
	role := c.PostForm("role")
	location := c.PostForm("location")
	content := c.PostForm("content")
	rating := 5

	ratingStr := c.PostForm("rating")
	if r, err := strconv.Atoi(ratingStr); err == nil && r >= 1 && r <= 5 {
		rating = r
	}

	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Review content is required"})
		return
	}

	if name == "" {
		name = user.DisplayName
	}

	_, err = models.CreateTestimonial(models.DB, user.ID, name, role, location, content, rating)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit review"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Thank you! Your review has been submitted and will be published after review.",
	})
}
