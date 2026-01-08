package handlers

import (
	"ecommerce/internal/repository"
	"ecommerce/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateProductRequest struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required,gt=0"`
	Stock int     `json:"stock"`
}

type UpdateProductRequest struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
	Stock *int     `json:"stock"`
}

func CreateProductHandler(productRepo *repository.ProductRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateProductRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid input")
			return
		}

		product, err := productRepo.CreateProduct(input.Name, input.Price, input.Stock)

		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusCreated, product)
	}
}

func GetAllProductsHandler(productRepo *repository.ProductRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		all_products, err := productRepo.GetAllProducts()

		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		c.JSON(http.StatusOK, all_products)
	}
}

func GetProductByIDHandler(productRepo *repository.ProductRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)

		if err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid id")
			return
		}

		product, err := productRepo.GetProductByID(id)

		if err != nil {
			if err.Error() == "No Product Found" { // because the error is already checked in repository itself
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		c.JSON(http.StatusOK, product)
	}
}

func UpdateProductHandler(productRepo *repository.ProductRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		idStr := c.Param("id")
		productID, err := strconv.Atoi(idStr)

		if err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid product id")
			return
		}
		var input UpdateProductRequest

		if err := c.ShouldBindJSON(&input); err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid input")
			return
		}

		existing, err := productRepo.GetProductByID(productID)

		if err != nil {
			utils.RespondError(c, http.StatusNotFound, "no product found")
			return
		}

		if input.Name != nil {
			existing.Name = *input.Name
		}

		if input.Price != nil {
			existing.Price = *input.Price
		}

		if input.Stock != nil {
			existing.Stock = *input.Stock
		}

		product, err := productRepo.UpdateProduct(productID, existing.Name, existing.Price, existing.Stock)

		if err != nil {
			if err.Error() == "No Product Found" {
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}

		c.JSON(http.StatusOK, product)
	}
}

func DeleteProductHandler(productRepo *repository.ProductRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		idStr := c.Param("id")
		productID, err := strconv.Atoi(idStr)

		if err != nil {
			utils.RespondError(c, http.StatusBadRequest, "invalid input")
			return
		}

		err = productRepo.DeleteProduct(productID)

		if err != nil {
			if err.Error() == "No Product Found" {
				utils.RespondError(c, http.StatusNotFound, "no product found")
				return
			}
			utils.RespondError(c, http.StatusInternalServerError, "internal server error")
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "product deleted successfully"})
	}
}
