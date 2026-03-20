package merkelstore

import "bytes"

// MergeProofSegments concatenates ordered path segments into one packed proof blob.
//
// Caller is responsible for segment ordering and dedup strategy. This function
// gives a deterministic merge primitive for Phase 1 scaffolding.
func MergeProofSegments(segments ...[]byte) []byte {
	if len(segments) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for _, seg := range segments {
		if len(seg) == 0 {
			continue
		}
		buf.Write(seg)
	}
	return buf.Bytes()
}
