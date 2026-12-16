package storage

import "errors"
import "sync"

type MemoryEngine struct {
	kVMap map[string]string
	mu sync.RWMutex
}

func NewMemoryEngine() *MemoryEngine {
	return &MemoryEngine{
		kVMap: make(map[string]string),
		mu: sync.RWMutex{},
	}
}

func (me *MemoryEngine) Put(key, value string) error {
	me.mu.Lock()
	defer me.mu.Unlock()

	me.kVMap[key] = value
	return nil
}

func (me *MemoryEngine) Get(key string) (string, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()

	value, ok := me.kVMap[key]

	if !ok {
		return "", errors.New("key not found")
	}

	return value, nil
}

func (me *MemoryEngine) Delete(key string) error {
	me.mu.Lock()
	defer me.mu.Unlock()
	_, ok := me.kVMap[key]

	if !ok {
		return errors.New("key not found")
	}

	delete(me.kVMap, key)
	return nil
}

func (me *MemoryEngine) Exists(key string) (bool, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	_, ok := me.kVMap[key]

	if !ok {
		return false, nil
	} else {
		return true, nil
	}

}
