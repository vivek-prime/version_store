package main

import (
	"fmt"
	"sync"
)

var once sync.Once
var instance *VersionStore

type VersionStore struct {
	keyDataStoreMap      map[string]KeyData
	mu                   sync.RWMutex
	DataRetrivalStrategy DataRetrivalStrategy
}

type KeyData struct {
	tsValueMap map[int]TSInfo
	tsList     []int
}

type TSInfo struct {
	value   string
	delFlag bool
}

func Initialise(dataRetrivalStrategy DataRetrivalStrategy) *VersionStore {
	once.Do(func() {
		instance = &VersionStore{
			keyDataStoreMap:      make(map[string]KeyData, 0),
			mu:                   sync.RWMutex{},
			DataRetrivalStrategy: dataRetrivalStrategy,
		}
	})
	return instance
}

func (v *VersionStore) Put(key, value string, ts int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	// check the key
	keyData, exists := v.keyDataStoreMap[key]
	if !exists {
		keyData = KeyData{
			tsValueMap: make(map[int]TSInfo, 0),
			tsList:     make([]int, 0),
		}
	}

	keyData.tsList = append(keyData.tsList, ts)
	keyData.tsValueMap[ts] = TSInfo{value: value, delFlag: false}

	v.keyDataStoreMap[key] = keyData
}

func (v *VersionStore) Delete(key string, ts int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	// check the key
	keyData, exists := v.keyDataStoreMap[key]
	if !exists {
		fmt.Printf("key : %v does not exists\n", key)
		return
	}

	keyData.tsList = append(keyData.tsList, ts)
	keyData.tsValueMap[ts] = TSInfo{value: NA, delFlag: true}

	v.keyDataStoreMap[key] = keyData
}

func (v *VersionStore) Get(key string, ts int) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	// check the key
	keyData, exists := v.keyDataStoreMap[key]
	if !exists {
		fmt.Printf("key : %v does not exists\n", key)
		return
	}

	v.DataRetrivalStrategy.Get(keyData, key, ts)
}
