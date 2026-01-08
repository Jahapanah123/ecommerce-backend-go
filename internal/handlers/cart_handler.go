package handlers

import (
	"ecommerce/internal/repository"
	"ecommerce/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateCartRequest struct {
	ProductID int64 `json:"product_id" binding:"required"`
	Quantity  int32 `json:"quantity" binding:"gt=0"`
}

type CartHandler struct {
	repo *repository.CartRepository
}

func NewCartHandler(repo *repository.CartRepository) *CartHandler {
	return &CartHandler{repo: repo}
}

func (h *CartHandler) AddToCartHandler(c *gin.Context) {

	userID := c.MustGet("user_id").(int64)

	var input CreateCartRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "invalid input")
		return
	}

	item, err := h.repo.AddToCart(userID, input.ProductID, input.Quantity)

	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"user_id":    item.UserID,
		"product_id": item.ProductID,
		"quantity":   item.Quantity,
		"created_at": item.CreatedAt,
	})

}

func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.MustGet("user_id").(int64)

	items, err := h.repo.GetCartWithProduct(userID)

	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	var total int64 // float64 is not safe

	for _, item := range items {
		total += int64(item.Price * float64(item.Quantity))
	}

	c.JSON(http.StatusOK, gin.H{
		"items":        items,
		"total_amount": total,
	})
}
