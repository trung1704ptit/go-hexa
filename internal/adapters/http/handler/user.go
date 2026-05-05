package handler

import (
	"errors"
	"net/http"
	"strconv"

	"go-hexa/internal/adapters/http/dto"
	"go-hexa/internal/application/user"
	"go-hexa/internal/ports"

	"github.com/gin-gonic/gin"
)

// UserHandler serves REST endpoints for users.
type UserHandler struct {
	usecase *user.UserUsecase
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(usecase *user.UserUsecase) *UserHandler {
	return &UserHandler{usecase: usecase}
}

// Create handles POST /users.
//
// @Summary      Create user
// @Description  Creates a user with email and name.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateUserRequest  true  "Payload"
// @Success      201   {object}  dto.UserResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /api/v1/users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if req.Email == "" || req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and name are required"})
		return
	}
	u, err := h.usecase.CreateUser(c.Request.Context(), req.Email, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}
	c.JSON(http.StatusCreated, dto.ToUserResponse(u))
}

// GetByID handles GET /users/:id.
//
// @Summary      Get user by ID
// @Description  Returns a single user by UUID.
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID (UUID)"
// @Success      200  {object}  dto.UserResponse
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := dto.ParseUserID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	u, err := h.usecase.GetUser(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ports.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load user"})
		return
	}
	c.JSON(http.StatusOK, dto.ToUserResponse(u))
}

// List handles GET /users?limit=&offset=.
//
// @Summary      List users
// @Description  Returns users with optional limit and offset pagination.
// @Tags         users
// @Produce      json
// @Param        limit   query     int  false  "Page size"
// @Param        offset  query     int  false  "Offset"
// @Success      200     {object}  dto.UserListResponse
// @Failure      500     {object}  dto.ErrorResponse
// @Router       /api/v1/users [get]
func (h *UserHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	users, err := h.usecase.ListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list users"})
		return
	}
	c.JSON(http.StatusOK, dto.UserListResponse{Items: dto.ToUserResponses(users)})
}
