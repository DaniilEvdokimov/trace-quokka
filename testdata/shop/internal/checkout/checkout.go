package checkout

import "example.org/shop/internal/invoice"

func Charge() int { return invoice.Total() }
