package base

func Mono(nums []int) bool {
	numsLen := len(nums) - 1
	firstElem := nums[0]
	lastElem := nums[len(nums)-1]

	if numsLen < 2 {
		return true
	}

	if firstElem < lastElem {
		for i := 0; i < numsLen; i++ {
			if nums[i] > nums[i+1] {
				return false
			}
		}
	} else {
		for i := 0; i < numsLen; i++ {
			if nums[i] < nums[i+1] {
				return false
			}
		}
	}

	return true
}
