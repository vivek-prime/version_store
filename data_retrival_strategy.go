package main

import (
	"fmt"
	"sort"
)

type DataRetrivalStrategy interface {
	Get(keyData KeyData, key string, ts int)
}

type DataRetrivalMonotonicStrategy struct {
}

func (v *DataRetrivalMonotonicStrategy) Get(keyData KeyData, key string, ts int) {
	// get the list
	tsList := keyData.tsList
	if len(tsList) == 0 {
		fmt.Printf("key : %v does not exists\n", key)
		return
	}

	found := false
	var tsCandidate int

	for i := len(tsList) - 1; i >= 0; i-- {
		if tsList[i] <= ts {
			tsCandidate = tsList[i]
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Invalid TS : %v for key : %v\n", ts, key)
		return
	}

	tsInfo := keyData.tsValueMap[tsCandidate]
	if tsInfo.delFlag {
		fmt.Printf("key : %v is deleted\n", key)
		return
	}

	fmt.Printf("Value for key : %v is %v\n", key, tsInfo.value)
}

type DataRetrivalBSearchStrategy struct {
}

func (v *DataRetrivalBSearchStrategy) Get(keyData KeyData, key string, ts int) {
	// get the list
	tsList := keyData.tsList
	if len(tsList) == 0 {
		fmt.Printf("key : %v does not exists\n", key)
		return
	}

	// sort in ascending order
	sort.Ints(tsList)

	// apply binary search to find the largest timestamp less than or equal to the given timestamp

	low, mid, high := 0, 0, len(tsList)-1

	for low < high {
		mid = (low + high + 1) / 2

		if tsList[mid] <= ts {
			low = mid
		} else {
			high = mid - 1
		}
	}

	if tsList[low] <= ts {
		tsCandidate := tsList[low]
		fmt.Printf("Value for key : %v is %v\n", key, keyData.tsValueMap[tsCandidate].value)
		return
	}

	fmt.Printf("key : %v does not exists\n", key)
}
