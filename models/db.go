package models

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}

	DB = db

	// Create tables
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		username TEXT UNIQUE NOT NULL,
		display_name TEXT,
		bio TEXT,
		avatar_url TEXT,
		background TEXT DEFAULT '#ffffff',
		email_verified INTEGER DEFAULT 0,
		plan TEXT DEFAULT 'free',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		url TEXT NOT NULL,
		icon TEXT,
		style TEXT DEFAULT 'rounded',
		clicks INTEGER DEFAULT 0,
		order_index INTEGER DEFAULT 0,
		is_active INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		token TEXT UNIQUE NOT NULL,
		user_id INTEGER NOT NULL,
		expires_at DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS click_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		link_id INTEGER NOT NULL,
		ip_address TEXT,
		user_agent TEXT,
		referrer TEXT,
		country TEXT,
		city TEXT,
		clicked_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (link_id) REFERENCES links(id)
	);

	CREATE TABLE IF NOT EXISTS user_domains (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		domain TEXT UNIQUE NOT NULL,
		is_verified INTEGER DEFAULT 0,
		verified_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		phone TEXT NOT NULL,
		amount REAL NOT NULL,
		currency TEXT DEFAULT 'KES',
		transaction_id TEXT UNIQUE,
		merchant_request_id TEXT,
		checkout_request_id TEXT,
		status TEXT DEFAULT 'pending',
		plan TEXT NOT NULL,
		paid_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS verification_tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token TEXT UNIQUE NOT NULL,
		expires_at DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS testimonials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		role TEXT,
		location TEXT,
		content TEXT NOT NULL,
		rating INTEGER DEFAULT 5,
		is_approved INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return db, nil
}

type User struct {
	ID             int64
	Email          string
	PasswordHash   string
	Username       string
	DisplayName    string
	Bio            string
	AvatarURL      string
	Background     string
	Theme          string
	WhatsApp       string
	EmailVerified  bool
	Plan           string
	CreatedAt      time.Time
}

type Link struct {
	ID         int64
	UserID     int64
	Title      string
	URL        string
	Icon       string
	Style      string
	Clicks     int
	OrderIndex int
	IsActive   bool
	CreatedAt  time.Time
}

type Session struct {
	ID        int64
	Token     string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

type ClickEvent struct {
	ID         int64
	LinkID     int64
	IPAddress  string
	UserAgent  string
	Referrer   string
	Country    string
	City       string
	ClickedAt  time.Time
}

type Payment struct {
	ID                  int64
	UserID              int64
	Phone               string
	Amount              float64
	Currency            string
	TransactionID       string
	MerchantRequestID   string
	CheckoutRequestID   string
	Status              string
	Plan                string
	PaidAt              *time.Time
	CreatedAt           time.Time
}

// User operations
func CreateUser(db *sql.DB, email, passwordHash, username string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO users (email, password_hash, username, plan) VALUES (?, ?, ?, 'free')",
		email, passwordHash, username,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	var u User
	var emailVerified int
	var avatarURL, displayName, bio, background, plan sql.NullString
	var createdAt sql.NullTime
	err := db.QueryRow(
		"SELECT id, email, password_hash, username, COALESCE(display_name,''), COALESCE(bio,''), COALESCE(avatar_url,''), COALESCE(background,'#ffffff'), email_verified, COALESCE(plan,'free'), created_at FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Username, &displayName, &bio, &avatarURL, &background, &emailVerified, &plan, &createdAt)
	if err != nil {
		return nil, err
	}
	u.AvatarURL = avatarURL.String
	u.DisplayName = displayName.String
	u.Bio = bio.String
	u.Background = background.String
	u.Plan = plan.String
	u.EmailVerified = emailVerified == 1
	u.CreatedAt = createdAt.Time
	return &u, nil
}

func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	var u User
	var emailVerified int
	var avatarURL, displayName, bio, background, plan sql.NullString
	var createdAt sql.NullTime
	err := db.QueryRow(
		"SELECT id, email, password_hash, username, COALESCE(display_name,''), COALESCE(bio,''), COALESCE(avatar_url,''), COALESCE(background,'#ffffff'), email_verified, COALESCE(plan,'free'), created_at FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Username, &displayName, &bio, &avatarURL, &background, &emailVerified, &plan, &createdAt)
	if err != nil {
		return nil, err
	}
	u.AvatarURL = avatarURL.String
	u.DisplayName = displayName.String
	u.Bio = bio.String
	u.Background = background.String
	u.Plan = plan.String
	u.EmailVerified = emailVerified == 1
	u.CreatedAt = createdAt.Time
	return &u, nil
}

func GetUserByID(db *sql.DB, id int64) (*User, error) {
	var u User
	var emailVerified int
	var avatarURL, displayName, bio, background, plan sql.NullString
	var createdAt sql.NullTime
	err := db.QueryRow(
		"SELECT id, email, password_hash, username, COALESCE(display_name,''), COALESCE(bio,''), COALESCE(avatar_url,''), COALESCE(background,'#ffffff'), email_verified, COALESCE(plan,'free'), created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Username, &displayName, &bio, &avatarURL, &background, &emailVerified, &plan, &createdAt)
	if err != nil {
		return nil, err
	}
	u.AvatarURL = avatarURL.String
	u.DisplayName = displayName.String
	u.Bio = bio.String
	u.Background = background.String
	u.Plan = plan.String
	u.EmailVerified = emailVerified == 1
	u.CreatedAt = createdAt.Time
	return &u, nil
}

func UpdateUserProfile(db *sql.DB, id int64, displayName, bio, background string) error {
	_, err := db.Exec(
		"UPDATE users SET display_name = ?, bio = ?, background = ? WHERE id = ?",
		displayName, bio, background, id,
	)
	return err
}

// Link operations
func CreateLink(db *sql.DB, userID int64, title, url, icon, style string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO links (user_id, title, url, icon, style) VALUES (?, ?, ?, ?, ?)",
		userID, title, url, icon, style,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetLinksByUserID(db *sql.DB, userID int64) ([]Link, error) {
	rows, err := db.Query(
		"SELECT id, user_id, title, url, icon, style, clicks, order_index, created_at FROM links WHERE user_id = ? ORDER BY order_index ASC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []Link
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.ID, &l.UserID, &l.Title, &l.URL, &l.Icon, &l.Style, &l.Clicks, &l.OrderIndex, &l.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, nil
}

func DeleteLink(db *sql.DB, id, userID int64) error {
	_, err := db.Exec("DELETE FROM links WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func GetLinkByID(db *sql.DB, id int64) (*Link, error) {
	var l Link
	err := db.QueryRow(
		"SELECT id, user_id, title, url, icon, style, clicks, order_index, created_at FROM links WHERE id = ?",
		id,
	).Scan(&l.ID, &l.UserID, &l.Title, &l.URL, &l.Icon, &l.Style, &l.Clicks, &l.OrderIndex, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func IncrementLinkClicks(db *sql.DB, id int64) error {
	_, err := db.Exec("UPDATE links SET clicks = clicks + 1 WHERE id = ?", id)
	return err
}

// Update user avatar
func UpdateUserAvatar(db *sql.DB, userID int64, avatarURL string) error {
	_, err := db.Exec("UPDATE users SET avatar_url = ? WHERE id = ?", avatarURL, userID)
	return err
}

// Update link order
func UpdateLinkOrder(db *sql.DB, linkID, userID int64, order int64) error {
	_, err := db.Exec("UPDATE links SET order_index = ? WHERE id = ? AND user_id = ?", order, linkID, userID)
	return err
}

// Toggle link active status
func ToggleLinkActive(db *sql.DB, linkID, userID int64) error {
	_, err := db.Exec("UPDATE links SET is_active = NOT is_active WHERE id = ? AND user_id = ?", linkID, userID)
	return err
}

// Delete user and cascade
func DeleteUser(db *sql.DB, userID int64) error {
	// Delete sessions first
	_, err := db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return err
	}

	// Delete links
	_, err = db.Exec("DELETE FROM links WHERE user_id = ?", userID)
	if err != nil {
		return err
	}

	// Delete user
	_, err = db.Exec("DELETE FROM users WHERE id = ?", userID)
	return err
}

// Get click events for a user's links
func GetClickEventsByUser(db *sql.DB, userID int64) ([]ClickEvent, error) {
	rows, err := db.Query(`
		SELECT ce.id, ce.link_id, ce.ip_address, ce.user_agent, ce.referrer, ce.country, ce.city, ce.clicked_at
		FROM click_events ce
		JOIN links l ON ce.link_id = l.id
		WHERE l.user_id = ?
		ORDER BY ce.clicked_at DESC
		LIMIT 100
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []ClickEvent
	for rows.Next() {
		var e ClickEvent
		if err := rows.Scan(&e.ID, &e.LinkID, &e.IPAddress, &e.UserAgent, &e.Referrer, &e.Country, &e.City, &e.ClickedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// Payment operations
func CreatePayment(db *sql.DB, userID int64, phone string, amount float64, merchantReqID, checkoutReqID, plan string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO payments (user_id, phone, amount, merchant_request_id, checkout_request_id, plan, status) VALUES (?, ?, ?, ?, ?, ?, 'pending')",
		userID, phone, amount, merchantReqID, checkoutReqID, plan,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func UpdatePaymentStatus(db *sql.DB, checkoutRequestID, transactionID string, status string) error {
	paidAt := time.Now()
	_, err := db.Exec(
		"UPDATE payments SET status = ?, transaction_id = ?, paid_at = ? WHERE checkout_request_id = ?",
		status, transactionID, paidAt, checkoutRequestID,
	)
	return err
}

func GetPaymentByCheckoutID(db *sql.DB, checkoutRequestID string) (*Payment, error) {
	var p Payment
	var paidAt sql.NullTime
	err := db.QueryRow(
		"SELECT id, user_id, phone, amount, currency, transaction_id, merchant_request_id, checkout_request_id, status, plan, paid_at, created_at FROM payments WHERE checkout_request_id = ?",
		checkoutRequestID,
	).Scan(&p.ID, &p.UserID, &p.Phone, &p.Amount, &p.Currency, &p.TransactionID, &p.MerchantRequestID, &p.CheckoutRequestID, &p.Status, &p.Plan, &paidAt, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	if paidAt.Valid {
		p.PaidAt = &paidAt.Time
	}
	return &p, nil
}

func UpdateUserPlan(db *sql.DB, userID int64, plan string) error {
	_, err := db.Exec("UPDATE users SET plan = ? WHERE id = ?", plan, userID)
	return err
}

func GetPaymentsByUser(db *sql.DB, userID int64) ([]Payment, error) {
	rows, err := db.Query(
		"SELECT id, user_id, phone, amount, currency, transaction_id, merchant_request_id, checkout_request_id, status, plan, paid_at, created_at FROM payments WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []Payment
	for rows.Next() {
		var p Payment
		var paidAt sql.NullTime
		if err := rows.Scan(&p.ID, &p.UserID, &p.Phone, &p.Amount, &p.Currency, &p.TransactionID, &p.MerchantRequestID, &p.CheckoutRequestID, &p.Status, &p.Plan, &paidAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			p.PaidAt = &paidAt.Time
		}
		payments = append(payments, p)
	}
	return payments, nil
}

// Session operations
func CreateSession(db *sql.DB, token string, userID int64, expiresAt time.Time) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)",
		token, userID, expiresAt,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetSessionByToken(db *sql.DB, token string) (*Session, error) {
	var s Session
	err := db.QueryRow(
		"SELECT id, token, user_id, expires_at, created_at FROM sessions WHERE token = ?",
		token,
	).Scan(&s.ID, &s.Token, &s.UserID, &s.ExpiresAt, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func DeleteSession(db *sql.DB, token string) error {
	_, err := db.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

func DeleteExpiredSessions(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM sessions WHERE expires_at < datetime('now')")
	return err
}

// Validate session - returns user if valid, nil if not
func ValidateSession(db *sql.DB, token string) (*User, error) {
	session, err := GetSessionByToken(db, token)
	if err != nil {
		return nil, err
	}

	// Check if expired
	if session.ExpiresAt.Before(time.Now()) {
		DeleteSession(db, token)
		return nil, nil
	}

	// Get user
	return GetUserByID(db, session.UserID)
}

// Update user theme
func UpdateUserTheme(db *sql.DB, userID int64, theme string) error {
	_, err := db.Exec("UPDATE users SET theme = ? WHERE id = ?", theme, userID)
	return err
}

// Save user WhatsApp number
func SaveUserWhatsApp(db *sql.DB, userID int64, whatsapp string) error {
	_, err := db.Exec("UPDATE users SET whatsapp = ? WHERE id = ?", whatsapp, userID)
	return err
}

// Create click event
func CreateClickEvent(db *sql.DB, linkID int64, ipAddress, userAgent, referrer, country, city string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO click_events (link_id, ip_address, user_agent, referrer, country, city) VALUES (?, ?, ?, ?, ?, ?)",
		linkID, ipAddress, userAgent, referrer, country, city,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// Get detailed click events
func GetClickEventsDetailed(db *sql.DB, userID int64) ([]ClickEvent, error) {
	rows, err := db.Query(`
		SELECT ce.id, ce.link_id, ce.ip_address, ce.user_agent, ce.referrer, ce.country, ce.city, ce.clicked_at
		FROM click_events ce
		JOIN links l ON ce.link_id = l.id
		WHERE l.user_id = ?
		ORDER BY ce.clicked_at DESC
		LIMIT 500
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []ClickEvent
	for rows.Next() {
		var e ClickEvent
		if err := rows.Scan(&e.ID, &e.LinkID, &e.IPAddress, &e.UserAgent, &e.Referrer, &e.Country, &e.City, &e.ClickedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// Domain operations
func AddUserDomain(db *sql.DB, userID int64, domain string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO user_domains (user_id, domain) VALUES (?, ?)",
		userID, domain,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserDomains(db *sql.DB, userID int64) ([]struct {
	ID     int64
	Domain string
	Verified bool
}, error) {
	rows, err := db.Query(
		"SELECT id, domain, is_verified FROM user_domains WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []struct {
		ID     int64
		Domain string
		Verified bool
	}
	for rows.Next() {
		var d struct {
			ID     int64
			Domain string
			Verified bool
		}
		var verified int
		if err := rows.Scan(&d.ID, &d.Domain, &verified); err != nil {
			return nil, err
		}
		d.Verified = verified == 1
		domains = append(domains, d)
	}
	return domains, nil
}

func DeleteUserDomain(db *sql.DB, domainID, userID int64) error {
	_, err := db.Exec("DELETE FROM user_domains WHERE id = ? AND user_id = ?", domainID, userID)
	return err
}

// Email verification
func CreateVerificationToken(db *sql.DB, userID int64, token string, expiresAt time.Time) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO verification_tokens (user_id, token, expires_at) VALUES (?, ?, ?)",
		userID, token, expiresAt,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func VerifyEmailToken(db *sql.DB, token string) (*User, error) {
	var userID int64
	var expiresAt time.Time
	err := db.QueryRow(
		"SELECT user_id, expires_at FROM verification_tokens WHERE token = ?",
		token,
	).Scan(&userID, &expiresAt)
	if err != nil {
		return nil, err
	}

	if expiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("token expired")
	}

	return GetUserByID(db, userID)
}

func MarkEmailVerified(db *sql.DB, userID int64) error {
	_, err := db.Exec("UPDATE users SET email_verified = 1 WHERE id = ?", userID)
	return err
}

// Testimonial model
type Testimonial struct {
	ID        int64
	UserID    int64
	Name      string
	Role      string
	Location  string
	Content   string
	Rating    int
	Approved  bool
	CreatedAt time.Time
}

// Create testimonial
func CreateTestimonial(db *sql.DB, userID int64, name, role, location, content string, rating int) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO testimonials (user_id, name, role, location, content, rating, is_approved) VALUES (?, ?, ?, ?, ?, ?, 0)",
		userID, name, role, location, content, rating,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// Get approved testimonials
func GetApprovedTestimonials(db *sql.DB) ([]Testimonial, error) {
	rows, err := db.Query(
		"SELECT id, user_id, name, role, location, content, rating, is_approved, created_at FROM testimonials WHERE is_approved = 1 ORDER BY created_at DESC LIMIT 10",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var testimonials []Testimonial
	for rows.Next() {
		var t Testimonial
		var approved int
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Role, &t.Location, &t.Content, &t.Rating, &approved, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Approved = approved == 1
		testimonials = append(testimonials, t)
	}
	return testimonials, nil
}

// Get all testimonials (for admin)
func GetAllTestimonials(db *sql.DB) ([]Testimonial, error) {
	rows, err := db.Query(
		"SELECT id, user_id, name, role, location, content, rating, is_approved, created_at FROM testimonials ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var testimonials []Testimonial
	for rows.Next() {
		var t Testimonial
		var approved int
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Role, &t.Location, &t.Content, &t.Rating, &approved, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Approved = approved == 1
		testimonials = append(testimonials, t)
	}
	return testimonials, nil
}

// Approve testimonial
func ApproveTestimonial(db *sql.DB, id int64) error {
	_, err := db.Exec("UPDATE testimonials SET is_approved = 1 WHERE id = ?", id)
	return err
}

// Delete testimonial
func DeleteTestimonial(db *sql.DB, id int64) error {
	_, err := db.Exec("DELETE FROM testimonials WHERE id = ?", id)
	return err
}

// PesaPal-compatible payment functions
func CreatePaymentV2(db *sql.DB, userID int64, plan string, amount int, status, orderID string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO payments (user_id, plan, amount, status, checkout_request_id, created_at) VALUES (?, ?, ?, ?, ?, datetime('now'))",
		userID, plan, amount, status, orderID,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func UpdatePaymentOrderID(db *sql.DB, orderID, checkoutRequestID string) error {
	_, err := db.Exec("UPDATE payments SET checkout_request_id = ? WHERE checkout_request_id = ?", checkoutRequestID, orderID)
	return err
}

func UpdatePaymentStatusV2(db *sql.DB, paymentID int64, status string) error {
	_, err := db.Exec("UPDATE payments SET status = ? WHERE id = ?", status, paymentID)
	if err != nil {
		return err
	}
	if status == "completed" {
		_, err = db.Exec("UPDATE payments SET paid_at = datetime('now') WHERE id = ?", paymentID)
	}
	return err
}

func GetPaymentByOrderID(db *sql.DB, orderID string) (*Payment, error) {
	row := db.QueryRow("SELECT id, user_id, phone, amount, currency, transaction_id, merchant_request_id, checkout_request_id, status, plan, paid_at, created_at FROM payments WHERE checkout_request_id = ? OR merchant_request_id = ?", orderID, orderID)
	
	var p Payment
	err := row.Scan(&p.ID, &p.UserID, &p.Phone, &p.Amount, &p.Currency, &p.TransactionID, &p.MerchantRequestID, &p.CheckoutRequestID, &p.Status, &p.Plan, &p.PaidAt, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetUserPayments(db *sql.DB, userID int64) ([]Payment, error) {
	rows, err := db.Query("SELECT id, user_id, phone, amount, currency, transaction_id, merchant_request_id, checkout_request_id, status, plan, paid_at, created_at FROM payments WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.UserID, &p.Phone, &p.Amount, &p.Currency, &p.TransactionID, &p.MerchantRequestID, &p.CheckoutRequestID, &p.Status, &p.Plan, &p.PaidAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, nil
}

func UpdateUserPlanV2(db *sql.DB, userID int64, plan string) error {
	_, err := db.Exec("UPDATE users SET plan = ? WHERE id = ?", plan, userID)
	return err
}

// Get weekly clicks for a user
func GetWeeklyClicks(db *sql.DB, userID int64) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COALESCE(SUM(l.clicks), 0)
		FROM links l
		WHERE l.user_id = ?
		AND l.created_at >= datetime('now', '-7 days')
	`, userID).Scan(&count)
	return count, err
}
