package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	_"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"-"`
}

type App struct {
	DB    *sql.DB
	Store *sessions.CookieStore
}

var templates *template.Template

func init() {
	templates = template.Must(template.ParseGlob("templates/*.html"))
}

// Database connection
func connectDB() *sql.DB {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "logindb")

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	// Create users table if it doesn't exist
	createTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}

	return db
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Hash password
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// Check password
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Handlers
func (app *App) homeHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := app.Store.Get(r, "session")
	
	data := struct {
		IsLoggedIn bool
		Username   string
	}{
		IsLoggedIn: session.Values["authenticated"] == true,
		Username:   fmt.Sprintf("%v", session.Values["username"]),
	}
	
	templates.ExecuteTemplate(w, "home.html", data)
}

func (app *App) loginPageHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := app.Store.Get(r, "session")
	if session.Values["authenticated"] == true {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	templates.ExecuteTemplate(w, "login.html", nil)
}

func (app *App) registerPageHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := app.Store.Get(r, "session")
	if session.Values["authenticated"] == true {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	templates.ExecuteTemplate(w, "register.html", nil)
}

func (app *App) loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" {
		http.Error(w, "Username and password required", http.StatusBadRequest)
		return
	}

	var user User
	var passwordHash string
	err := app.DB.QueryRow("SELECT id, username, email, password_hash FROM users WHERE username = $1", username).
		Scan(&user.ID, &user.Username, &user.Email, &passwordHash)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !checkPasswordHash(password, passwordHash) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	session, _ := app.Store.Get(r, "session")
	session.Values["authenticated"] = true
	session.Values["username"] = user.Username
	session.Values["user_id"] = user.ID
	session.Save(r, w)

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *App) registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")

	if username == "" || email == "" || password == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	var exists bool
	err := app.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 OR email = $2)", username, email).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists {
		http.Error(w, "Username or email already exists", http.StatusConflict)
		return
	}

	// Hash password
	hashedPassword, err := hashPassword(password)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	// Insert user
	_, err = app.DB.Exec("INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3)", 
		username, email, hashedPassword)
	if err != nil {
		http.Error(w, "Error creating user", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *App) dashboardHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := app.Store.Get(r, "session")
	
	if session.Values["authenticated"] != true {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := struct {
		Username string
	}{
		Username: fmt.Sprintf("%v", session.Values["username"]),
	}

	templates.ExecuteTemplate(w, "dashboard.html", data)
}

func (app *App) logoutHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := app.Store.Get(r, "session")
	session.Values["authenticated"] = false
	delete(session.Values, "username")
	delete(session.Values, "user_id")
	session.Save(r, w)
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	db := connectDB()
	defer db.Close()

	// Create session store
	store := sessions.NewCookieStore([]byte("your-secret-key-change-this"))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
	}

	app := &App{
		DB:    db,
		Store: store,
	}

	r := mux.NewRouter()
	
	// Routes
	r.HandleFunc("/", app.homeHandler)
	r.HandleFunc("/login", app.loginPageHandler).Methods("GET")
	r.HandleFunc("/login", app.loginHandler).Methods("POST")
	r.HandleFunc("/register", app.registerPageHandler).Methods("GET")
	r.HandleFunc("/register", app.registerHandler).Methods("POST")
	r.HandleFunc("/dashboard", app.dashboardHandler)
	r.HandleFunc("/logout", app.logoutHandler)

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}