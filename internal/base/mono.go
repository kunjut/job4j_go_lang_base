package base

func Mono(nums []int) bool {
	numsLen := len(nums) - 1

	if numsLen < 2 {
		return true
	}

	up := true
	dn := true

	for i := 0; i < numsLen; i++ {
		if nums[i] > nums[i+1] {
			up = false
		}
		if nums[i] < nums[i+1] {
			dn = false
		}
	}

	return up || dn
}
