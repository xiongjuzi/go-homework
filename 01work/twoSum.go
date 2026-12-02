package main

import "fmt"

func twoSum(nums []int, target int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	m := make(map[int]int)
	for i, key := range nums {
		fmt.Println(i, key)
		m[nums[i]] = i
	}
	for j, _ := range nums {
		if m[target-nums[j]] != 0 {
			return []int{j, m[target-nums[j]]}
		}
	}

	return []int{}
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
}
