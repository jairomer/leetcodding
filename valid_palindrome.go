package main

import (
	"fmt"
	"strings"
	"unicode"
)

func preprocess(s string) string {
	evaluated_s := ""

	// 1. Convert all letters into lowercase.
	s = strings.ToLower(s)
	//fmt.Printf("toLower: %s\n", s)
	// 2. Removing non-alphanumeric characters.
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			evaluated_s = evaluated_s + string(r)
		}
	}
	//fmt.Printf("No Unicode: %s\n", evaluated_s)
	// 3. Remove center character if odd
	if len(evaluated_s) == 0 || len(evaluated_s) == 1 {
		return evaluated_s
	}
	is_odd := len(evaluated_s)%2 != 0
	to_remove := len(evaluated_s) / 2
	post_s := ""
	for i, r := range evaluated_s {
		if !(is_odd && i == to_remove) {
			post_s = post_s + string(r)
		}
	}
	//fmt.Printf("post_s: %s\n", post_s)
	return post_s
}

func isPalindrome(s string) bool {
	if len(s) == 0 || len(s) == 1 {
		return true
	}
	post_s := preprocess(s)
	//fmt.Printf("post_s: %s\n", post_s)
	if len(post_s) == 0 || len(post_s) == 1 {
		return true
	}
	// Postprocessed string needs to verify the following property:
	for i, _ := range post_s {
		if post_s[i] != post_s[len(post_s)-i-1] {
			return false
		}
	}
	return true
}

func isPalindromeMemoryEfficient(s string) bool {
	if len(s) == 0 {
		return true
	}

	s = strings.ToLower(s)

	start := 0
	last := len(s) - 1
	for start <= last {
		valStart := rune(s[start])
		valLast := rune(s[last])
		if !(unicode.IsLetter(valStart) || unicode.IsNumber(valStart)) {
			// Increment until an evaluating character is found
			start += 1
		} else if !(unicode.IsLetter(valLast) || unicode.IsNumber(valLast)) {
			// Decrement until an evaluating character is found
			last -= 1
		} else {
			// Evaluate both characters
			if valStart != valLast {
				return false
			}
			start += 1
			last -= 1
		}
	}
	// If no mismatching characters have been found
	return true
}

func verify(s string) {
	r := "is not a Palindrome"
	if isPalindromeMemoryEfficient(s) {
		r = "is a Palindrome"
	}
	fmt.Printf("Verify %s: %s\n", s, r)
}

func main() {
	verify("A2B4C6B7A")                      // is NOT palindrome
	verify("A2B2C2B2A")                      // is a palindrome
	verify("A4B5A4")                         // is NOT a palindrome
	verify("A man, a plan, a canal: Panama") // is palindrome
	verify("race a car")                     // is NOT palindrome
	verify("0P")                             // is NOT palindrome
	verify(" ")                              // is a palindrome
	verify("a")                              // is a palindrome
	verify("a.")                             // is a palindrome
	verify(".a")                             // is a palindrome
	verify(".,")                             // is NOT a palindrome
}
