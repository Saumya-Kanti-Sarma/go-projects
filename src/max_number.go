package main

import (
	"fmt"
)

func maxNumber(nums []int) int {
	if len(nums) == 0 {
		return -1
	}
	max := nums[0]
	for _, num := range nums {
		if num > max {
			max = num
		}
	}
	return max
}
func main() {
	test := [][]int{{1, 3, -4, 2, -5, 6}, {-5, 8, -7, 6, 1, 0, 4}}

	for _, arr := range test {
		res := maxNumber(arr)
		fmt.Print(res, "\n")
	}
}
