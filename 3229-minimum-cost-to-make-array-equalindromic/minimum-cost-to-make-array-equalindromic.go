import (
	"math"
	"slices"
	"strconv"
)

var pals []int64 // all palindromes up to 10 digits, built once

func reverse(s string) string {
	b := []byte(s)
	for l, r := 0, len(b)-1; l < r; l, r = l+1, r-1 {
		b[l], b[r] = b[r], b[l]
	}
	return string(b)
}

func init() {
	for i := 1; i <= 100000; i++ {
		c := strconv.Itoa(i)
		rc := reverse(c)
		for _, temp := range []string{c + rc, c + rc[1:]} {
			num, _ := strconv.ParseInt(temp, 10, 64)
			pals = append(pals, num)
		}
	}
	slices.Sort(pals)
}

func minimumCost(nums []int) int64 {
	slices.Sort(nums)
	med := int64(nums[len(nums)/2])

	// idx = first palindrome >= median
	idx, _ := slices.BinarySearch(pals, med)

	var ans int64 = math.MaxInt64
	for j := idx - 1; j <= idx; j++ { // largest <= median, smallest >= median
		if j < 0 || j >= len(pals) {
			continue
		}
		x := pals[j]
		var cost int64
		for _, v := range nums {
			d := int64(v) - x
			if d < 0 {
				d = -d
			}
			cost += d
		}
		ans = min(ans, cost)
	}
	return ans
}