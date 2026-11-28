package modifiers

import (
	"financialExchange/enum"
	"time"
)

// это функция обертка которая необходима для передачи анонимной функции в качестве аргумента
func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order {
	return func(order enum.Order) enum.Order {
		order.Filled = min(order.Filled+sellerQuantity, order.Quantity)

		if order.Filled >= order.Quantity {
			order.Status = enum.OrderStatusFilled
		} else if order.Filled > 0 {
			order.Status = enum.OrderStatusPartiallyFilled
		} else {
			order.Status = enum.OrderStatusNew
		}

		order.UpdatedAt = time.Now().UTC()
		return order
	}
}