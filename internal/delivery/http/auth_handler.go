package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/burakorkmez/react_go_tutorial/internal/usecase"
)

type AuthHandler struct {
	Usecase *usecase.AuthUsecase
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login godoc
// @Summary Login user
// @Description Login and get JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param login body LoginRequest true "Login"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {

	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return err
	}

	token, err := h.Usecase.Login(req.Email, req.Password)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"token": token,
	})
}

// Register godoc
// @Summary Register user
// @Description Create new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param register body RegisterRequest true "Register"
// @Success 200 {object} map[string]interface{}
// @Router /register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {

	var req RegisterRequest

	if err := c.BodyParser(&req); err != nil {
		return err
	}

	err := h.Usecase.Register(req.Username, req.Email, req.Password)

	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "User created successfully",
	})
}