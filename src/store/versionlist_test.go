package store_test

import (
	"fmt"
	"myeth/src/store"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_findPrev_findNext(t *testing.T) {
	vl := store.NewVersionList()

	// 添加一些版本号
	vl.AddVersion(10)
	vl.AddVersion(20)
	vl.AddVersion(30)
	vl.AddVersion(40)

	// 测试 FindPrev
	target := uint64(25)
	if prev, err := vl.FindPrev(target); err != nil {
		fmt.Printf("FindPrev(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindPrev(%d): %d\n", target, prev)
	}

	// 测试 FindNext
	target = 25
	if next, err := vl.FindNext(target); err != nil {
		fmt.Printf("FindNext(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindNext(%d): %d\n", target, next)
	}

	// 边界测试
	target = 5
	if prev, err := vl.FindPrev(target); err != nil {
		fmt.Printf("FindPrev(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindPrev(%d): %d\n", target, prev)
	}

	target = 10
	if prev, err := vl.FindPrev(target); err != nil {
		fmt.Printf("FindPrev(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindPrev(%d): %d\n", target, prev)
	}

	target = 40
	if next, err := vl.FindNext(target); err != nil {
		fmt.Printf("FindNext(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindNext(%d): %d\n", target, next)
	}

	target = 50
	if next, err := vl.FindNext(target); err != nil {
		fmt.Printf("FindNext(%d) error: %v\n", target, err)
	} else {
		fmt.Printf("FindNext(%d): %d\n", target, next)
	}
}

func Test_GetBoundingVersions(t *testing.T) {
	vl := store.NewVersionList()

	// 添加测试数据
	vl.AddVersion(10)
	vl.AddVersion(20)
	vl.AddVersion(30)
	vl.AddVersion(40)

	tests := []struct {
		start, end uint64
		expected   []uint64
		expectErr  bool
	}{
		{5, 50, []uint64{10, 20, 30, 40}, false},  // Case 1, start <= min && max <= end
		{5, 30, []uint64{10, 20, 30}, false},      // Case 2, start <= min < end <= max
		{15, 50, []uint64{10, 20, 30, 40}, false}, // case 3, min < start < max <= end
		{15, 25, []uint64{10, 20, 30}, false},     // Case 4, min < start < end < max
		{10, 40, []uint64{10, 20, 30, 40}, false}, // case 5, Start at min and end at max
		{50, 60, nil, true},                       // case 6, start > max
		{1, 5, nil, true},                         // case 7, end < min

	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("Case %d", i+1), func(t *testing.T) {
			result, err := vl.GetBoundingVersions(test.start, test.end)
			if test.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expected, result)
			}
		})
	}
}
