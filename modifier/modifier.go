package modifiers

import (
	"errors"
	"financialExchange/enum"
	"time"
)

var (
	ErrWrongSides      = errors.New("перепутаны стороны заявок: ожидалась пара Buy/Sell")
	ErrSymbolMismatch  = errors.New("несовпадение валютных пар")
	ErrOrderInactive   = errors.New("одна из заявок уже завершена")
	ErrPriceMismatch   = errors.New("цена покупки ниже цены продажи")
	ErrInvalidQuantity = errors.New("некорректный объём сделки")
)

func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order {
	return func(order enum.Order) enum.Order {
		order.Filled = min(order.Filled + sellerQuantity, order.Quantity)

		if order.Filled >= order.Quantity {
			order.Status = enum.OrderStatusFilled
		} else {
			order.Status = enum.OrderStatusPartiallyFilled
		}
		return order
	}
}

func MutateOrderFill(quantity float64) func(*enum.Order) error {
	return func(order *enum.Order) error {
		if !order.IsActive() {
			return ErrOrderInactive
		}
		if quantity <= 0 || quantity > order.Remaining() {
			return ErrInvalidQuantity
		}

		order.Filled += quantity
		order.UpdatedAt = time.Now().UTC()

		if order.Remaining() <= 0 {
			order.Status = enum.OrderStatusFilled
		} else {
			order.Status = enum.OrderStatusPartiallyFilled
		}
		return nil
	}
}

func MatchOrderPair(tradeOut *enum.Trade) func(sellOrder, buyOrder *enum.Order) error {
	return func(sellOrder, buyOrder *enum.Order) error {
		if buyOrder.Side != enum.SideBuy || sellOrder.Side != enum.SideSell {
			return ErrWrongSides
		}
		if buyOrder.Symbo != sellOrder.Symbo {
			return ErrSymbolMismatch
		}
		if !buyOrder.IsActive() || !sellOrder.IsActive() {
			return ErrOrderInactive
		}
		if buyOrder.Price < sellOrder.Price {
			return ErrPriceMismatch
		}

		qty := min(buyOrder.Remaining(), sellOrder.Remaining())
		if qty <= 0 {
			return ErrInvalidQuantity
		}

		now := time.Now().UTC()

		buyOrder.Filled += qty
		buyOrder.UpdatedAt = now
		if buyOrder.Remaining() <= 0 {
			buyOrder.Status = enum.OrderStatusFilled
		} else {
			buyOrder.Status = enum.OrderStatusPartiallyFilled
		}

		sellOrder.Filled += qty
		sellOrder.UpdatedAt = now
		if sellOrder.Remaining() <= 0 {
			sellOrder.Status = enum.OrderStatusFilled
		} else {
			sellOrder.Status = enum.OrderStatusPartiallyFilled
		}

		if tradeOut != nil {
			*tradeOut = enum.Trade{
				Symbol:      buyOrder.Symbo,
				BuyOrderID:  buyOrder.ID,
				SellOrderID: sellOrder.ID,
				BuyerID:     buyOrder.TraderID,
				SellerID:    sellOrder.TraderID,
				Price:       enum.RoundPrice(sellOrder.Price),
				Quantity:    qty,
				ExecutedAt:  now,
			}
		}

		return nil
	}
}