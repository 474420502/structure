// Package compare provides reusable key comparators for the ordered
// containers in this repository.
//
// # Standard contract
//
// Every ordered container expects the same comparator contract:
//
//   - a negative result means k1 < k2
//   - a positive result means k1 > k2
//   - zero means k1 == k2
//
// Any, AnyDesc, ArrayAny, ArrayLenAny, RunesDesc and RunesLenDesc follow this
// contract directly. They are accepted by every tree, set, map, priority
// queue, heap, and list in the repository.
package compare

// Compare is the signature shared by every comparator.
type Compare[T any] func(k1, k2 T) int

// ArrayType is the ordered byte-slice and string key family.
type ArrayType interface {
	[]byte | string
}

// DefaultAny is the scalar key family supported by the generic comparators.
type DefaultAny interface {
	int | int64 | int32 | int8 | float32 | float64 | uint8 | uint | uint32 | uint64
}

// Any compares scalar keys in ascending order using the standard contract.
func Any[T DefaultAny](k1, k2 T) int {
	switch {
	case k1 > k2:
		return 1
	case k1 < k2:
		return -1
	default:
		return 0
	}
}

// AnyDesc compares scalar keys in descending order using the standard
// contract.
func AnyDesc[T DefaultAny](k1, k2 T) int {
	switch {
	case k1 > k2:
		return -1
	case k1 < k2:
		return 1
	default:
		return 0
	}
}

// ArrayAny compares byte slices and strings lexicographically with shorter
// values first. It follows the standard contract.
func ArrayAny[T ArrayType](k1, k2 T) int {
	switch {
	case len(k1) > len(k2):
		for i := 0; i < len(k2); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return 1
	case len(k1) < len(k2):
		for i := 0; i < len(k1); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return -1
	default:
		for i := 0; i < len(k1); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return 0
	}
}

// ArrayLenAny compares byte slices and strings by length first and then
// lexicographically. It follows the standard contract.
func ArrayLenAny[T ArrayType](k1, k2 T) int {
	switch {
	case len(k1) > len(k2):
		return 1
	case len(k1) < len(k2):
		return -1
	default:
		for i := 0; i < len(k1); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return 0
	}
}

// RunesDesc compares rune slices in descending order using the standard
// contract.
func RunesDesc(k1, k2 []rune) int { return -compareRunes(k1, k2, false) }

// RunesLenDesc compares rune slices by length first and then lexicographically,
// in descending order. It follows the standard contract.
func RunesLenDesc(k1, k2 []rune) int { return -compareRunes(k1, k2, true) }

// compareRunes compares rune slices in ascending order. When byLen is true,
// length is compared before content.
func compareRunes(k1, k2 []rune, byLen bool) int {
	if byLen {
		if len(k1) > len(k2) {
			return 1
		}
		if len(k1) < len(k2) {
			return -1
		}
	} else if len(k1) > len(k2) {
		for i := 0; i < len(k2); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return 1
	} else if len(k1) < len(k2) {
		for i := 0; i < len(k1); i++ {
			if k1[i] != k2[i] {
				if k1[i] > k2[i] {
					return 1
				}
				return -1
			}
		}
		return -1
	}
	for i := 0; i < len(k1) && i < len(k2); i++ {
		if k1[i] != k2[i] {
			if k1[i] > k2[i] {
				return 1
			}
			return -1
		}
	}
	return 0
}
