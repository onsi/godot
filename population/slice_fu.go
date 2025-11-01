package population

import "sort"

func SortAndDedupe(arr []int) []int {
	sort.Ints(arr)
	nDup := 0
	for i := len(arr) - 1; i > 0; i-- {
		if arr[i] == arr[i-1] {
			nDup++
		} else if nDup > 0 {
			arr = append(arr[:i], arr[i+nDup:]...)
			nDup = 0
		}
	}
	if nDup > 0 {
		arr = arr[nDup:]
	}
	return arr
}
