package utils

import (
	"github.com/ShreyasMM567/file-upload-backend/internal/types"
)

func MergeRanges(ranges []types.ByteRange) []types.ByteRange {
	if len(ranges) == 0 {
		return ranges
	}
	// sort by Start
	ranges = MergeSortRanges(ranges)

	result := []types.ByteRange{ranges[0]}
	for _, r := range ranges[1:] {
		last := result[len(result)-1]
		if r.Start <= last.End+1 {
			if r.End > last.End {
				last.End = r.End
				result[len(result)-1] = last
			}
		} else {
			result = append(result, r)
		}
	}
	return result
}
