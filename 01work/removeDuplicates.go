package main

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}
	return slow + 1
}

/*func main() {
	i := removeDuplicates([]int{1, 2, 2, 3, 4, 4, 5})
	fmt.Println(i)
}
*/
