package main

import (
	"fmt"
	"math"
)

func ans1(seed string, start int, length int) string {
	password := seed
	for i := 0; len(password) <= start+length; i++ {
		sub := password[i : 2*i+1]
		reverse := make([]byte, len(sub))
		for i := range sub {
			reverse[len(sub)-i-1] = sub[i]
		}
		password += string(reverse)
	}
	return password[start-1 : start-1+length]
}

func nthchar(seed string, n int64) string {
	l := int64(len(seed))
	if n < l {
		return seed[n : n+1]
	}
	g := n - l
	m := int64((math.Sqrt(float64(1+8*g)) - 1) / 2.0)
	offset := g - ((m * (m + 1)) / 2)
	// fmt.Printf("%v %v %v %v\n", g, m, offset, (m*(m+1))/2)
	return nthchar(seed, m*2-offset)
}

func ans2(seed string, start int, length int, delta int64) string {
	res := ""
	for i := delta + int64(start) - 1; i < delta+int64(start)+int64(length)-1; i++ {
		res += nthchar(seed, i)
	}
	return res
}

func main() {
	var seed string
	var start int
	var length int

	fmt.Scanf("Seed: %s", &seed)
	fmt.Scanf("Password start: %d", &start)
	fmt.Scanf("Password length: %d", &length)

	fmt.Printf("Selected Password : %s\n", ans1(seed, start, length))
	fmt.Printf("Selected Password : %s\n", ans2(seed, start, length, 100000000000000))
	fmt.Printf("Selected Password : %s\n", ans2(seed, start, length, 0))
}
