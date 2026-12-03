package storage

import (
	"errors"
	"sync"
)

// sync.Mutex полностью блокирует доступ и для чтения и для записи. 
// RWMutex позволяет потокам читать данные одновременно, но запись осуществляется только одним потоком

var (
	ErrNotFound = errors.New("item not found")
	ErrSameKey  = errors.New("keys must be different")
)

type Store[K comparable, V any] struct {
	mutex sync.RWMutex
	items map[K]V
}

func NewStore[K comparable, V any](capacity int) * Store[K, V]{
	return &Store[K, V]{
		items: make(map[K]V, capacity),
	}
}

func (store *Store[K, V]) Put(key K, value V) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.items[key] = value
}

func (store *Store[K, V]) Get(key K) (V, bool) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	value, ok := store.items[key]
	return value, ok
}

func (store *Store[K, V]) Delete(key K) bool {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	
	if _, ok := store.items[key]; !ok {
		return false
	}

	delete(store.items, key)
	return true
}

func (store *Store[K, V]) Update(key K, modif func(V) V) (V, bool) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	value, ok := store.items[key]
	if !ok {
		var zero V
		return zero, false
	}

	UpdatedValue := modif(value)
	store.items[key] = UpdatedValue
	
	return UpdatedValue, true
}

func (storage *IndexedStorage[K, V]) Mutate(key K, mutate func(value *V) error) error {
	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	value, ok := storage.data[key]
	if !ok {
		return ErrNotFound
	}

	if err := mutate(&value); err != nil {
		return err
	}

	storage.data[key] = value
	return nil
}

func (storage *IndexedStorage[K, V]) UpdatePair(keySell, keyBuy K, mutate func(valueSell, valueBuy *V) error) error {
	if keySell == keyBuy {
		return ErrSameKey
	}

	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	valueSell, okSell := storage.data[keySell]
	valueBuy, okBuy := storage.data[keyBuy]

	if !okSell || !okBuy {
		return ErrNotFound
	}

	if err := mutate(&valueSell, &valueBuy); err != nil {
		return err
	}

	storage.data[keySell] = valueSell
	storage.data[keyBuy] = valueBuy

	return nil
}

type IndexedStorage[K comparable, V any] struct {
	//требует уточнения
	mutex sync.RWMutex
	order []K
	byKey map[K]int	//Позволяет за О(1) узнать порядок ключа в срезе
	data map[K]V	//Хранилище значений по ключу
}

func NewIndexedStorage[K comparable, V any](capacity int) *IndexedStorage[K , V]{
	return &IndexedStorage[K, V]{
		order: make([]K, 0, capacity),
		byKey: make(map[K]int, capacity),
		data: make(map[K]V, capacity),
	}
}

func (storage *IndexedStorage[K, V]) Put(key K, newValue V){
	storage.mutex.Lock()
	defer storage.mutex. Unlock()

	if _, ok := storage.byKey[key]; ok{
		storage.data[key] = newValue
		// fmt.Println("Значение изменено с".value."на")
		return
	}
	storage.byKey[key] = len(storage.order)
	storage.order = append(storage.order, key)
	storage.data[key] = newValue
}

func (storage *IndexedStorage[K, V]) Delete(key K) bool {
	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	indexInSlice, ok := storage.byKey[key]
	if !ok {
		return false
	}

	// Сдвиг вместо обмена с последним - сохраняем порядок вставки.
	storage.order = append(storage.order[:indexInSlice], storage.order[indexInSlice+1:]...)
	for i := indexInSlice; i < len(storage.order); i++ {
		storage.byKey[storage.order[i]] = i
	}
	delete(storage.byKey, key)
	delete(storage.data, key)
	return true
}

func (indexStore *IndexedStorage[K, V]) Ordered() []V{
	indexStore.mutex.RLock()
	defer indexStore.mutex.RUnlock()

	out := make([]V, len(indexStore.order))
	for index, value := range indexStore.order{
		out[index] = indexStore.data[value]
	}
	return out
}

type Storage[T comparable] struct{
	storage map[T]struct{}
}//хранение универсальных множеств

func NewStorage[T comparable](capacity int) *Storage[T] {
	return &Storage[T]{
		storage: make(map[T] struct{}, capacity),
	}
}

func (s *Storage[T]) Add(item T) {
	s.storage[item] = struct{}{}
}

func (s *Storage[T]) Set(value T) {
	s.storage[value] = struct{}{}
}

func (s *Storage[T]) Remove(value T) {
	delete(s.storage, value)
}

func (s *Storage[T]) Has(value T) bool {
	_, ok := s.storage[value]
	return ok
}

func (s *Storage[T]) Length() int {
	return len(s.storage)
}

func (s *Storage[T]) Items() []T {
	outSlice := make([]T, 0, len(s.storage))
	for value := range s.storage {
		outSlice = append(outSlice, value)
	}
	return outSlice
}

// Get возвращает значение по ключу и признак его наличия (для IndexedStorage).
func (storage *IndexedStorage[K, V]) Get(key K) (V, bool) {
	storage.mutex.RLock()
	defer storage.mutex.RUnlock()

	value, ok := storage.data[key]
	return value, ok
}

// Update атомарно заменяет значение по ключу, применяя modifier.
func (storage *IndexedStorage[K, V]) Update(key K, modifier func(V) V) (V, bool) {
	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	value, ok := storage.data[key]
	if !ok {
		var zero V
		return zero, false
	}

	updated := modifier(value)
	storage.data[key] = updated
	return updated, true
}
