package main

import "fmt"

// 求元素和，是给定的值
func myTest(a [5]int, target int) {
	for i := 0; i < len(a)-1; i++ {
		for j := i + 1; j < len(a); j++ {
			if a[i]+a[j] == target {
				fmt.Printf("(%d,%d)\n", i, j)
			}
		}
	}
}

func main() {
	// 定义数组
	arr1 := [5]int{1, 2, 3, 4, 5}
	myTest(arr1, 8)
}
