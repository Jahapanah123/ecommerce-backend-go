package handlers

import (
	"ecommerce/internal/repository"
	"ecommerce/internal/utils"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserRegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateEmailRequest struct {
	Email    *string `json:"email" binding:"email"`
	Password string  `json:"password"`
}

type UpdatePasswordRequest struct {
	NewPassword *string `json:"new_password" binding:"min=6"`
	Password    string  `json:"password"`
}

func CreateUserHandler(repo1 *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		var input UserRegisterRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid email or password")
			return
		}

		hashedPassword, err := utils.HashPassword(input.Password)
		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		user, err := repo1.CreateUser(input.Email, hashedPassword)

		//rather checking strings error, we do this way
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					utils.RespondError(c, http.StatusConflict, "email already resigtered")
					return
				}
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusOK, user)
	}
}

func LoginUserHandler(repo1 *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		var input UserLoginRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid email or password")
			return
		}
		user, err := repo1.LoginUser(input.Email)

		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondError(c, http.StatusUnauthorized, "invalid email id")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		err = utils.CheckPassword(input.Password, user.PasswordHash)

		if err != nil {
			utils.RespondError(c, http.StatusUnauthorized, "incorrect password")
			return
		}

		token, err := utils.GenerateToken(int64(user.ID), user.Role)
		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token": token,
			"user": gin.H{
				"user_id":   user.ID,
				"user_role": user.Role,
			},
		})

	}
}

func GetUserByEmailHandler(repo1 *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := c.Query("email") // query param, isme struct nh banate to hold the user input

		if email == "" {
			utils.RespondError(c, http.StatusBadRequest, "email is required")
			return
		}

		user, err := repo1.GetUserByEmail(email)

		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"user_id":    user.ID,
			"email":      user.Email,
			"role":       user.Role,
			"created_at": user.CreatedAt,
		})
	}
}

func UpdateUserEmailHandler(repo1 *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		idStr := c.Param("id")
		userID, err := strconv.Atoi(idStr)

		if err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid id ")
			return
		}

		var input UpdateEmailRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid input")
			return
		}

		existing, err := repo1.GetUserByID(userID)

		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		err = utils.CheckPassword(input.Password, existing.PasswordHash)
		if err != nil {
			utils.RespondError(c, http.StatusUnauthorized, "incorrect password")
			return
		}

		if input.Email != nil {
			existing.Email = *input.Email
		}

		user, err := repo1.UpdateUserEmail(userID, existing.Email)

		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"user_id":   user.ID,
			"new email": user.Email,
			"role":      user.Role,
		})
	}
}

func UpdateUserPasswordHandler(repo1 *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		idStr := c.Param("id")
		userID, err := strconv.Atoi(idStr)

		if err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid id")
			return
		}

		var input UpdatePasswordRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid input")
			return
		}

		existing, err := repo1.GetUserByID(userID)

		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		err = utils.CheckPassword(input.Password, existing.PasswordHash)
		if err != nil {
			utils.RespondError(c, http.StatusUnauthorized, "incorrect password")
			return
		}

		if input.NewPassword != nil {
			hashedPassword, err := utils.HashPassword(*input.NewPassword)
			if err != nil {
				utils.RespondError(c, http.StatusInternalServerError, "internal server error")
				return
			}
			existing.PasswordHash = hashedPassword
		}

		user, err := repo1.UpdateUserPassword(userID, existing.PasswordHash)

		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "password successfully changed",
			"user_id": user.ID,
			"email":   user.Email,
			"role":    user.Role,
		})
	}
}
