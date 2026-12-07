package collections

func RotateLeft(nums []int, k int) []int {
	n := len(nums)
	if n == 0 {
		return []int{}
	}
	k = k % n
	if k < 0 {
		k += n
	}
	result := make([]int, 0, n)
	result = append(result, nums[k:]...)
	result = append(result, nums[:k]...)
	return result
}

func Unique(words []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, w := range words {
		if seen[w] {
			continue
		}
		seen[w] = true
		result = append(result, w)
	}
	return result
}
