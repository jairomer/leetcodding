package main

import "fmt"

// Array of integers nums: [3, 5, 1, 4, -8]
// Integer target=5

// Problem: x + y = 5

/*
Brute Force Approach

3,5 = 8
3,1 = 4
3,4 = 7
...
1,4 = 5 -> [2,3]]

Time: O(n)*O(n) = O(n^2)
Space: O(1) (Constant, only the array itself)

These kinds of algorithms can usually be improved to
time: O(n)
space: O(n)

This is better because we can usually buy more memory, but not
more time...
*/

// Return: indices of the two numbers such that they add up to target.
func twoSum_bruteforce(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return []int{}
}

/*
[3 4 9 6 4] target=8

Evaluate:
current + x = target
x = target - current

current = 3 -> x = 5
current = 4 -> x = 4
...
if current + x == target then return [idx(current), idx(x)]

To achieve this, we will need to remember the values we
go over and their indices.
*/
func twoSum_appr1(nums []int, target int) []int {
	memo := map[int]int{}

	for i := 0; i < len(nums); i++ {
		x := target - nums[i]
		j, ok := memo[x]
		if ok {
			return []int{j, i}
		} else {
			memo[x] = i
		}
	}

	return []int{}
}

// func main() {
// 	nums := []int{1, 2, 3, 4}
// 	target := 5
//
// 	fmt.Println(twoSum_appr1(nums, target))
// }
