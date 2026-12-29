package orderedmap

// The zero value is an empty map ready to use. An OrderedMap must not be
// copied after first use; use Copy instead.
type OrderedMap struct {
	kv map[interface{}]*Element
	ll list
}

func NewOrderedMap() *OrderedMap {
	return &OrderedMap{
		kv: make(map[interface{}]*Element),
	}
}

// NewOrderedMapWithCapacity creates a map with enough pre-allocated space to
// hold the specified number of elements.
func NewOrderedMapWithCapacity(capacity int) *OrderedMap {
	return &OrderedMap{
		kv: make(map[interface{}]*Element, capacity),
	}
}

// Get returns the value for a key. If the key does not exist, the second return
// parameter will be false and the value will be nil.
func (m *OrderedMap) Get(key interface{}) (interface{}, bool) {
	element, ok := m.kv[key]
	if ok {
		return element.Value, true
	}

	return nil, false
}

// Set will set (or replace) a value for a key. If the key was new, then true
// will be returned. The returned value will be false if the value was replaced
// (even if the value was the same).
func (m *OrderedMap) Set(key, value interface{}) bool {
	if m.kv == nil {
		// Allow the zero value to be used without a constructor.
		m.kv = make(map[interface{}]*Element)
	}
	_, alreadyExist := m.kv[key]
	if alreadyExist {
		m.kv[key].Value = value
		return false
	}

	element := m.ll.PushBack(key, value)
	m.kv[key] = element
	return true
}

// GetOrDefault returns the value for a key. If the key does not exist, returns
// the default value instead.
func (m *OrderedMap) GetOrDefault(key, defaultValue interface{}) interface{} {
	if element, ok := m.kv[key]; ok {
		return element.Value
	}

	return defaultValue
}

// GetElement returns the element for a key. If the key does not exist, the
// pointer will be nil.
func (m *OrderedMap) GetElement(key interface{}) *Element {
	element, ok := m.kv[key]
	if ok {
		return element
	}

	return nil
}

// Len returns the number of elements in the map.
func (m *OrderedMap) Len() int {
	return len(m.kv)
}

// Keys returns all of the keys in the order they were inserted. If a key was
// replaced it will retain the same position. To ensure most recently set keys
// are always at the end you must always Delete before Set.
func (m *OrderedMap) Keys() (keys []interface{}) {
	keys = make([]interface{}, 0, m.Len())
	for el := m.Front(); el != nil; el = el.Next() {
		keys = append(keys, el.Key)
	}
	return keys
}

// Delete will remove a key from the map. It will return true if the key was
// removed (the key did exist).
func (m *OrderedMap) Delete(key interface{}) (didDelete bool) {
	element, ok := m.kv[key]
	if ok {
		m.ll.Remove(element)
		delete(m.kv, key)
	}

	return ok
}

// Clear removes all elements so the map can be reused.
func (m *OrderedMap) Clear() {
	size := m.Len()
	for key, element := range m.kv {
		element.next, element.prev = nil, nil
		delete(m.kv, key)
	}
	if len(m.kv) != 0 {
		// Keys containing NaN cannot be removed with delete.
		m.kv = make(map[interface{}]*Element, size)
	}
	m.ll = list{}
}

// Front will return the element that is the first (oldest Set element). If
// there are no elements this will return nil.
func (m *OrderedMap) Front() *Element {
	return m.ll.Front()
}

// Back will return the element that is the last (most recent Set element). If
// there are no elements this will return nil.
func (m *OrderedMap) Back() *Element {
	return m.ll.Back()
}

// Copy returns a new OrderedMap with the same elements.
// Using Copy while there are concurrent writes may mangle the result.
func (m *OrderedMap) Copy() *OrderedMap {
	m2 := NewOrderedMapWithCapacity(m.Len())

	for el := m.Front(); el != nil; el = el.Next() {
		m2.Set(el.Key, el.Value)
	}

	return m2
}

// Has checks if a key exists in the map.
func (m *OrderedMap) Has(key interface{}) bool {
	_, exists := m.kv[key]
	return exists
}

// Swap swaps the positions of two elements in the ordered map by their keys.
// If either key does not exist, it returns false.
// If both keys exist and are swapped (or are the same key), it returns true.
func (m *OrderedMap) Swap(key1, key2 interface{}) bool {
	e1, ok1 := m.kv[key1]
	e2, ok2 := m.kv[key2]
	if !ok1 || !ok2 {
		return false
	}
	if e1 == e2 {
		return true
	}
	m.ll.Swap(e1, e2)
	return true
}
