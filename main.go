package main

import (
	"financialExchange/enum"
	"financialExchange/modifier"
	"financialExchange/storage"
	"fmt"
	"log/slog"
	"os"
	"time"
	"uuid"
)

func main() {
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	// currencies := storage.NewStorage[string](5)
	// currencies.Add("BTC-RUB")
	// currencies.Add("ETH-RUB")
	// currencies.Add("USD-RUB")
	// currencies.Add("USD-RUB")

	// lengthOfCurrencies := currencies.Length()
	// logger.Info("Работа с валютами:",
	//  slog.Int("Количество уникальных комбинаций", lengthOfCurrencies))

	// traderStore := storage.NewStore[uuid.UUID, float64](10)
	// traderID := uuid.NewV7()

	// traderStore.Put(traderID, 50000.0004)
	// logger.Info("Новый трейдер добавлен в хранилище:",
	//  slog.String("UUID", traderID.String()),
	// slog.Float64("Начальный баланс", 50000.0004))

	// if balance, ok := traderStore.Get(traderID); ok{
	// 	logger.Info("поиск в хранилище:",
	//  	slog.String("найден трейдер с UUID", traderID.String()),
	// 	slog.Float64("его текущий баланс", balance))
	// }else{
	// 	logger.Error("элемент не найден в хранилище:",
	//  	slog.String("проверьте UUID", traderID.String()),)
	// }

	orderBook := storage.NewIndexedStorage[uuid.UUID, enum.Order](10)

	tradeJournal := storage.NewIndexedStorage[uuid.UUID, enum.Trade](10)

	uuidOrder1 := uuid.NewV7()
	uuidOrder2 := uuid.NewV7()
	now := time.Now().UTC()

	orderBuy := enum.Order{
		ID:        uuidOrder1,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideBuy,
		Type:      enum.OrderTypeLimit,
		Symbo:     "USD",
		Price:     1000.00,
		Quantity:  2.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	orderSell := enum.Order{
		ID:        uuidOrder2,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideSell,
		Type:      enum.OrderTypeLimit,
		Symbo:     "USD",
		Price:     1000.00,
		Quantity:  1.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	fmt.Scanln()

	logger.Info("Заявки созданы", "buy_order", orderBuy, "sell_order", orderSell)
	orderBook.Put(uuidOrder1, orderBuy)
	orderBook.Put(uuidOrder2, orderSell)

	fmt.Scanln()

	// принимаем Trade из matchOrders и сохраняем в отдельное хранилище.
	trade, ok := matchOrders(orderBook, orderBuy.ID, orderSell.ID, logger)
	if ok {
		tradeJournal.Put(trade.ID, trade)
		logger.Info("Сделка сохранена в журнале",
			slog.String("trade_id", trade.ID.String()),
			slog.String("symbol", trade.Symbol),
			slog.Float64("price", trade.Price),
			slog.Float64("quantity", trade.Quantity),
			slog.Time("executed_at", trade.ExecutedAt),
		)
	} else {
		logger.Warn("Сделка не состоялась — в журнал ничего не записано")
	}

	fmt.Scanln()

	// Контроль: перечитываем заявки из книги (локальные orderBuy/orderSell устарели)
	if b, ok := orderBook.Get(orderBuy.ID); ok {
		logger.Info("Итоговое состояние заявки на покупку", "order", b)
	}
	if s, ok := orderBook.Get(orderSell.ID); ok {
		logger.Info("Итоговое состояние заявки на продажу", "order", s)
	}
	for i, t := range tradeJournal.Ordered() {
		logger.Info("Журнал сделок", slog.Int("n", i+1), slog.Any("trade", t))
	}

	fmt.Scanln()

	// Повторное сведение: sell-заявка уже исполнена, ожидаем отказ.
	if _, ok := matchOrders(orderBook, orderBuy.ID, orderSell.ID, logger); !ok {
		logger.Info("Повторное сведение отклонено — заявка уже исполнена")
	}
	logger.Info("Контроль журнала", slog.Int("всего_сделок", len(tradeJournal.Ordered())))

	fmt.Scanln()
}

// matchOrders пытается свести две заявки (покупку и продажу) и, если это
// возможно, исполняет сделку. Возвращает структуру Trade и true, если
// сделка состоялась; иначе — нулевой Trade и false.
func matchOrders(orderBook *storage.IndexedStorage[uuid.UUID, enum.Order],
	buyID, sellID uuid.UUID, logger *slog.Logger) (enum.Trade, bool) {

	// Шаг 1. Извлекаем обе заявки из книги ордеров.
	// Если хотя бы одной нет в хранилище - сводить нечего.
	buyOrder, buyOk := orderBook.Get(buyID)
	sellOrder, sellOk := orderBook.Get(sellID)

	if !buyOk || !sellOk {
		logger.Error("Возникли ошибки с поиском заказов в хранилище")
		return enum.Trade{}, false
	}

	// Проверяем стороны: buyID — покупка, sellID — продажа.
	if buyOrder.Side != enum.SideBuy || sellOrder.Side != enum.SideSell {
		logger.Warn("Перепутаны стороны заявок: ожидалась пара Buy/Sell")
		return enum.Trade{}, false
	}

	// Шаг 2. Инструменты (валютные пары) должны совпадать.
	if buyOrder.Symbo != sellOrder.Symbo {
		logger.Warn("Сделка не может быть осуществлена в связи с несовпадением валют")
		return enum.Trade{}, false
	}

	// Шаг 3. Обе заявки должны быть активны (New или PartiallyFilled).
	if !buyOrder.IsActive() || !sellOrder.IsActive() {
		logger.Warn("Заказы уже завершены")
		return enum.Trade{}, false
	}

	// Шаг 4. Цена покупателя не должна быть ниже цены продавца.
	if buyOrder.Price < sellOrder.Price {
		logger.Info("Сделка не может быть совершена из-за несовпадения цен")
		return enum.Trade{}, false
	}

	// Шаг 5. Объём сделки — минимум из неисполненных остатков заявок.
	quantityTrade := min(buyOrder.Remaining(), sellOrder.Remaining())
	if quantityTrade <= 0 {
		logger.Warn("Нулевой объём сделки")
		return enum.Trade{}, false
	}

	// Шаг 6
	// modifier увеличивает Filled и выставляет статус.
	updatedBuyOrder, ok := orderBook.Update(buyID, modifiers.ModifierForOrder(quantityTrade))
	if !ok {
		logger.Error("Не удалось обновить buyOrder")
		return enum.Trade{}, false
	}

	updatedSellOrder, ok := orderBook.Update(sellID, modifiers.ModifierForOrder(quantityTrade))
	if !ok {
		logger.Error("Не удалось обновить sellOrder — откат buyOrder")
		orderBook.Update(buyID, modifiers.ModifierForOrder(-quantityTrade))
		return enum.Trade{}, false
	}

	// Шаг 7. Формируем запись о состоявшейся сделке.
	// Цена исполнения — цена продавца (maker), округлённая до копеек.
	trade := enum.Trade{
		ID:          uuid.NewV7(),
		Symbol:      updatedBuyOrder.Symbo,
		BuyOrderID:  updatedBuyOrder.ID,
		SellOrderID: updatedSellOrder.ID,
		BuyerID:     updatedBuyOrder.TraderID,
		SellerID:    updatedSellOrder.TraderID,
		Price:       enum.RoundPrice(updatedSellOrder.Price),
		Quantity:    quantityTrade,
		ExecutedAt:  time.Now().UTC(),
	}

	logger.Info("Заявки обновлены", "buy_order", updatedBuyOrder, "sell_order", updatedSellOrder)
	logger.Info("Сделка успешно проведена",
		slog.Float64("quantity", quantityTrade),
		slog.Any("buy_order", updatedBuyOrder),
		slog.Any("sell_order", updatedSellOrder),
	)

	return trade, true
}