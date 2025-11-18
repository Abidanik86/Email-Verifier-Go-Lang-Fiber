package main

import (
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// User model (demo)
type User struct {
	Email          string    `json:"email"`
	IsVerified     bool      `json:"is_verified"`
	CreatedAt      time.Time `json:"created_at"`
	VerifiedAt     time.Time `json:"verified_at,omitempty"`
	VerifyToken    string    `json:"-"`
	TokenExpiresAt time.Time `json:"token_expires_at"`
}

// In-memory store (real life-এ DB ব্যবহার করবে)
var (
	userMu sync.RWMutex
	users  = make(map[string]*User)
	tokens = make(map[string]string)
)

type RequestBody struct {
	Email string `json:"email"`
}

func main() {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":      "ok",
			"status_code": 200,
			"message":     "API is working",
		})
	})

	app.Get("/register", func(c *fiber.Ctx) error {
		var body RequestBody
		if err := c.BodyParser(&body); err != nil {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Invalid request body",
			})
		}
		if body.Email == "" {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Email is required",
			})
		}
		userMu.Lock()
		defer userMu.Unlock()

		// Check if user already exists
		if existing, ok := users[body.Email]; ok {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "User already exists",
				"data":        existing,
			})
		}

		token := uuid.NewString()
		expires := time.Now().Add(15 * time.Minute)
		u, ok := users[body.Email]
		if !ok {
			u = &User{
				Email:     body.Email,
				CreatedAt: time.Now(),
			}
			users[body.Email] = u
		}
		u.VerifyToken = token
		u.TokenExpiresAt = expires
		tokens[token] = body.Email

		verificationlink := "http://localhost:3000/verify?token=" + token
		return c.JSON(fiber.Map{
			"status":      "success",
			"status_code": 200,
			"message":     "Verification email sent",
			"data": fiber.Map{
				"verification_link": verificationlink,
			},
		})

	})
	// 2) Verify route – token check & mark user as verified
	app.Get("/verify/:token", func(c *fiber.Ctx) error {
		token := c.Params("token")

		if token == "" {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Token is required",
			})
		}
		userMu.Lock()

		defer userMu.Unlock()
		email, ok := tokens[token]
		if !ok {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Invalid token",
			})
		}
		u, ok := users[email]
		if !ok {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "User not found",
			})
		}

		if time.Now().After(u.TokenExpiresAt) {
			delete(tokens, token)
			u.VerifyToken = ""
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 400,
				"message":     "Token has expired",
			})
		}
		u.IsVerified = true
		u.VerifiedAt = time.Now()
		u.VerifyToken = ""
		delete(tokens, token)
		return c.JSON(fiber.Map{
			"status":      "success",
			"status_code": 200,
			"message":     "Email verified successfully",
			"data":        u,
		})
	})

	app.Get("/user/:email", func(c *fiber.Ctx) error {
		email := c.Params("email")
		userMu.RLock()
		defer userMu.RUnlock()

		u, ok := users[email]
		if !ok {
			return c.JSON(fiber.Map{
				"status":      "failed",
				"status_code": 404,
				"message":     "User not found",
			})
		}
		return c.JSON(u)
	})
	log.Println("Server running ")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}
