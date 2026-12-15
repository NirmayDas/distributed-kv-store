package storage

import "errors"

type MemoryEngine struct {
	kVMap map[string]string
}

func NewMemoryEngine() *MemoryEngine {
	return &MemoryEngine{
		kVMap: make(map[string]string),
	}
}

func (me *MemoryEngine) Put(key, value string) error {
	me.kVMap[key] = value
	return nil
}

func (me *MemoryEngine) Get(key string) (string, error) {
	value, ok := me.kVMap[key]

	if !ok {
		return "", errors.New("key not found")
	}

	return value, nil
}

func (me *MemoryEngine) Delete(key string) error {
	_, ok := me.kVMap[key]

	if !ok {
		return errors.New("key not found")
	}

	delete(me.kVMap, key)
	return nil
}

func (me *MemoryEngine) Exists(key string) (bool, error) {
	_, ok := me.kVMap[key]

	if !ok {
		return false, nil
	} else {
		return true, nil
	}

}
