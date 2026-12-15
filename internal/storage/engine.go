package storage

type StorageEngine interface {
	Put(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
	Exists(key string) (bool, error)
}
