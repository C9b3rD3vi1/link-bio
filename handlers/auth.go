package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"link-bio/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Auth context key
const UserIDKey = "userID"

// Register page
func Register(c *gin.Context) {
	// Check if already logged in
	sessionToken, _ := c.Cookie("session")
	if sessionToken != "" {
		user, err := models.ValidateSession(models.DB, sessionToken)
		if err == nil && user != nil {
			// Already logged in - redirect to dashboard or next
			redirect := c.Query("redirect")
			if redirect != "" {
				c.Redirect(http.StatusFound, redirect)
			} else {
				c.Redirect(http.StatusFound, "/dashboard")
			}
			return
		}
	}

	plan := c.Query("plan")
	c.HTML(http.StatusOK, "register.html", gin.H{"plan": plan})
}

// Handle registration
func HandleRegister(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")
	username := strings.ToLower(strings.TrimSpace(c.PostForm("username")))

	// Validation
	if email == "" || password == "" || username == "" {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "All fields are required"})
		return
	}

	// Email validation
	if !strings.Contains(email, "@") {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Invalid email address"})
		return
	}

	// Username validation
	if len(username) < 3 || len(username) > 20 {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Username must be 3-20 characters"})
		return
	}
	if !isAlphanumeric(username) {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Username can only contain letters and numbers"})
		return
	}

	// Password validation
	if len(password) < 6 {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Password must be at least 6 characters"})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Failed to process registration"})
		return
	}

	// Create user
	userID, err := models.CreateUser(models.DB, email, string(hashedPassword), username)
	if err != nil {
		c.HTML(http.StatusOK, "register.html", gin.H{"error": "Email or username already exists"})
		return
	}

	// Auto-login after registration
	sessionToken := uuid.New().String()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	models.CreateSession(models.DB, sessionToken, userID, expiresAt)
	c.SetCookie("session", sessionToken, 86400*7, "/", "", false, true)

	// Redirect to dashboard or upgrade page based on plan
	plan := c.PostForm("plan")
	if plan == "pro" || plan == "business" {
		c.Redirect(http.StatusFound, "/upgrade")
	} else {
		c.Redirect(http.StatusFound, "/dashboard")
	}
}

// Login page
func Login(c *gin.Context) {
	// Check if already logged in
	sessionToken, _ := c.Cookie("session")
	if sessionToken != "" {
		user, err := models.ValidateSession(models.DB, sessionToken)
		if err == nil && user != nil {
			// Already logged in - redirect to dashboard or next
			redirect := c.Query("redirect")
			if redirect != "" {
				c.Redirect(http.StatusFound, redirect)
			} else {
				c.Redirect(http.StatusFound, "/dashboard")
			}
			return
		}
	}

	registered := c.Query("registered")
	redirect := c.Query("redirect")
	c.HTML(http.StatusOK, "login.html", gin.H{
		"registered": registered == "true",
		"redirect":   redirect,
	})
}

// Handle login
func HandleLogin(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")

	// Validation
	if email == "" || password == "" {
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Email and password are required"})
		return
	}

	fmt.Println("Login attempt for:", email)

	user, err := models.GetUserByEmail(models.DB, email)
	if err != nil {
		fmt.Println("GetUserByEmail error:", err)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Invalid email or password"})
		return
	}

	fmt.Println("User found:", user.Email, "Hash:", user.PasswordHash[:20])

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		fmt.Println("bcrypt error:", err)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Invalid email or password"})
		return
	}

	// Create session
	sessionToken := uuid.New().String()
	expiresAt := time.Now().Add(7 * 24 * time.Hour) // 7 days
	
	_, err = models.CreateSession(models.DB, sessionToken, user.ID, expiresAt)
	if err != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "Failed to create session"})
		return
	}

	// Set cookie
	c.SetCookie("session", sessionToken, 86400*7, "/", "", false, true)

	// Redirect to intended page or dashboard
	redirect := c.Query("redirect")
	if redirect == "" {
		redirect = "/dashboard"
	}
	c.Redirect(http.StatusFound, redirect)
}

// Logout
func Logout(c *gin.Context) {
	sessionToken, err := c.Cookie("session")
	if err == nil && sessionToken != "" {
		models.DeleteSession(models.DB, sessionToken)
	}
	
	c.SetCookie("session", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}

// Auth middleware
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie("session")
		if err != nil || sessionToken == "" {
			c.Redirect(http.StatusFound, "/login?redirect=" + c.Request.URL.Path)
			c.Abort()
			return
		}

		// Validate session
		user, err := models.ValidateSession(models.DB, sessionToken)
		if err != nil || user == nil {
			c.SetCookie("session", "", -1, "/", "", false, true)
			c.Redirect(http.StatusFound, "/login?redirect=" + c.Request.URL.Path)
			c.Abort()
			return
		}

		// Set user ID in context
		c.Set(UserIDKey, user.ID)
		c.Next()
	}
}

// Dashboard
func Dashboard(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	user, _ := models.GetUserByID(models.DB, userID)
	links, _ := models.GetLinksByUserID(models.DB, userID)

	// Calculate total clicks
	totalClicks := 0
	for _, link := range links {
		totalClicks += link.Clicks
	}

	// Calculate this week's clicks (from link created dates)
	weeklyClicks := 0
	for _, link := range links {
		// Links created in last 7 days contribute their clicks
		if time.Since(link.CreatedAt) < 7*24*time.Hour {
			weeklyClicks += link.Clicks
		}
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"user":         user,
		"links":        links,
		"totalClicks": totalClicks,
		"weeklyClicks": weeklyClicks,
	})
}

// Edit profile
func EditProfile(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	user, _ := models.GetUserByID(models.DB, userID)
	c.HTML(http.StatusOK, "profile.html", gin.H{"user": user})
}

// Update profile
func UpdateProfile(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	displayName := c.PostForm("display_name")
	bio := c.PostForm("bio")
	background := c.PostForm("background")

	err := models.UpdateUserProfile(models.DB, userID, displayName, bio, background)
	if err != nil {
		user, _ := models.GetUserByID(models.DB, userID)
		c.HTML(http.StatusOK, "profile.html", gin.H{"user": user, "error": "Failed to update profile"})
		return
	}

	user, _ := models.GetUserByID(models.DB, userID)
	c.HTML(http.StatusOK, "profile.html", gin.H{
		"user":    user,
		"success": "Profile updated successfully!",
	})
}

// Manage links
func ManageLinks(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	links, _ := models.GetLinksByUserID(models.DB, userID)
	
	success := c.Query("success")
	
	c.HTML(http.StatusOK, "links.html", gin.H{
		"links": links,
		"success": success,
	})
}

// Create link
func CreateLink(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	title := strings.TrimSpace(c.PostForm("title"))
	url := strings.TrimSpace(c.PostForm("url"))
	icon := c.PostForm("icon")
	style := c.PostForm("style")

	// Validation
	if title == "" || url == "" {
		links, _ := models.GetLinksByUserID(models.DB, userID)
		c.HTML(http.StatusOK, "links.html", gin.H{"links": links, "error": "Title and URL are required"})
		return
	}

	// Basic URL validation
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	_, err := models.CreateLink(models.DB, userID, title, url, icon, style)
	if err != nil {
		links, _ := models.GetLinksByUserID(models.DB, userID)
		c.HTML(http.StatusOK, "links.html", gin.H{"links": links, "error": "Failed to create link"})
		return
	}

	c.Redirect(http.StatusFound, "/dashboard/links?success=Link created successfully!")
}

// Delete link
func DeleteLink(c *gin.Context) {
	userID := c.GetInt64(UserIDKey)
	linkID := c.Param("id")

	linkIDInt, err := strconv.ParseInt(linkID, 10, 64)
	if err != nil {
		c.HTML(http.StatusOK, "links.html", gin.H{"error": "Invalid link ID"})
		return
	}

	err = models.DeleteLink(models.DB, linkIDInt, userID)
	if err != nil {
		c.HTML(http.StatusOK, "links.html", gin.H{"error": "Failed to delete link"})
		return
	}

	c.Redirect(http.StatusFound, "/dashboard/links?success=Link deleted successfully!")
}

// View public profile
func ViewProfile(c *gin.Context) {
	username := c.Param("username")
	user, err := models.GetUserByUsername(models.DB, username)
	if err == sql.ErrNoRows {
		c.HTML(http.StatusOK, "404.html", nil)
		return
	}

	links, _ := models.GetLinksByUserID(models.DB, user.ID)
	c.HTML(http.StatusOK, "public.html", gin.H{
		"user":  user,
		"links": links,
	})
}

// Track link click - redirects to actual URL while tracking
func TrackLink(c *gin.Context) {
	linkID := c.Param("id")

	linkIDInt, err := strconv.ParseInt(linkID, 10, 64)
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// Get the link's URL
	link, err := models.GetLinkByID(models.DB, linkIDInt)
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// Increment click counter
	models.IncrementLinkClicks(models.DB, linkIDInt)

	// Redirect to the actual URL
	c.Redirect(http.StatusFound, link.URL)
}

// Helper function
func isAlphanumeric(s string) bool {
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}
