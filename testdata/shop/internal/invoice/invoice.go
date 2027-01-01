package invoice

import "example.org/shop/internal/money"

func Total() int { return money.Round(125) }
