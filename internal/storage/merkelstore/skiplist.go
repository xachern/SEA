package merkelstore

import (
	"fmt"

	"github.com/RoaringBitmap/roaring"
)

// EncodeUpdateBlocksToRoaring serializes block numbers to roaring bitmap bytes.
func EncodeUpdateBlocksToRoaring(blocks []uint64) ([]byte, error) {
	bm := roaring.New()
	for _, b := range blocks {
		if b > uint64(^uint32(0)) {
			return nil, fmt.Errorf("block number %d exceeds uint32 range for roaring", b)
		}
		bm.Add(uint32(b))
	}
	return bm.ToBytes(), nil
}

// DecodeUpdateBlocksFromRoaring deserializes roaring bytes to sorted block numbers.
func DecodeUpdateBlocksFromRoaring(data []byte) ([]uint64, error) {
	bm := roaring.New()
	if err := bm.UnmarshalBinary(data); err != nil {
		return nil, fmt.Errorf("decode roaring bitmap: %w", err)
	}
	out := make([]uint64, 0, bm.GetCardinality())
	it := bm.Iterator()
	for it.HasNext() {
		out = append(out, uint64(it.Next()))
	}
	return out, nil
}

// FilterBlocksInRange extracts update blocks inside [start, end].
func FilterBlocksInRange(blocks []uint64, start, end uint64) []uint64 {
	if start > end {
		return nil
	}
	out := make([]uint64, 0, len(blocks))
	for _, b := range blocks {
		if b >= start && b <= end {
			out = append(out, b)
		}
	}
	return out
}
