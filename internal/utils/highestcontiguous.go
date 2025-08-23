package utils

import (
	"github.com/ShreyasMM567/file-upload-backend/internal/types"
)

func HighestContiguous(ranges []types.ByteRange) int64 {
	ranges = MergeRanges(ranges)
	if len(ranges) == 0 {
		return 0
	}
	return ranges[0].End + 1
}
