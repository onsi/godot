package kvdb

import (
	"errors"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
)

type KV interface {
	Has(key string) bool
	Get(key string) ([]byte, error)
	Put(key string, value []byte) error
	Delete(key string) error
	Close() error
	AllKeys() []string
}

type ReadOnlyKV interface {
	Has(key string) bool
	Get(key string) ([]byte, error)
	AllKeys() []string
}

var ErrNotFound = errors.New("key not found")

type KVLevelDB struct {
	db *leveldb.DB
}

func NewKVLevelDB(path string) (*KVLevelDB, error) {
	db, err := leveldb.OpenFile(path, nil)
	if err != nil {
		return nil, err
	}
	return &KVLevelDB{db: db}, nil
}

func NewReadOnlyKVLevelDB(path string) (*KVLevelDB, error) {
	db, err := leveldb.OpenFile(path, &opt.Options{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	return &KVLevelDB{db: db}, nil
}

func (kv *KVLevelDB) AllKeys() []string {
	iter := kv.db.NewIterator(nil, nil)
	out := []string{}
	for iter.Next() {
		key := iter.Key()
		out = append(out, string(key))
	}
	iter.Release()
	return out
}

func (kv *KVLevelDB) Close() error {
	return kv.db.Close()
}

func (kv *KVLevelDB) Has(key string) bool {
	has, _ := kv.db.Has([]byte(key), nil)
	return has
}

func (kv *KVLevelDB) Get(key string) ([]byte, error) {
	data, err := kv.db.Get([]byte(key), nil)
	if err == leveldb.ErrNotFound {
		return nil, ErrNotFound
	}
	return data, err
}

func (kv *KVLevelDB) Put(key string, value []byte) error {
	return kv.db.Put([]byte(key), value, nil)
}

func (kv *KVLevelDB) Delete(key string) error {
	return kv.db.Delete([]byte(key), nil)
}
