package model

import "errors"

var (
	ErrProductNotFound = errors.New("invalid sku")

	ErrCartNotFound       = errors.New("cart not found")
	ErrItemNotFoundInCart = errors.New("item not found in cart")
)
