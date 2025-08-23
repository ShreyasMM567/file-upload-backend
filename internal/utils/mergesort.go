package utils

import "github.com/ShreyasMM567/file-upload-backend/internal/types"

func MergeSortRanges(ranges []types.ByteRange) []types.ByteRange {
	if len(ranges) <= 1 {
		return ranges
	}

	mid := len(ranges) / 2
	left := MergeSortRanges(ranges[:mid])
	right := MergeSortRanges(ranges[mid:])

	return merge(left, right)
}

func merge(left, right []types.ByteRange) []types.ByteRange {
	result := make([]types.ByteRange, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i].Start <= right[j].Start {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}
