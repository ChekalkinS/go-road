package main

import (
	"fmt"
)

func NewRunningAvg() func(int64) float64 {
	var sum int64
	var count int64

	return func(x int64) float64 {
		sum += x
		count += 1

		return float64(sum) / float64(count)
	}
}

func NewRateQuota(limit int) func(cost int) bool {
	remaining := limit

	return func(cost int) bool {
		if cost == 0 || cost > remaining {
			return false
		} else {
			remaining -= cost
			return true
		}
	}
}

func ClampSum(minVal, maxVal int64, nums ...int64) int64 {

	var res int64

	if minVal > maxVal {
		buff := maxVal
		maxVal = minVal
		minVal = buff
	}

	for _, x := range nums {
		if x < minVal {
			x = minVal
		}

		if x > maxVal {
			x = maxVal
		}

		res += x
	}

	return res
}

func main() {
	// проверка NewRunningAvg
	avg := NewRunningAvg()
	fmt.Println(avg(10))
	fmt.Println(avg(20))
	fmt.Println(avg(30))

	avg2 := NewRunningAvg()
	fmt.Println(avg2(100))

	fmt.Println("----------")

	// проверка NewRateQuota
	q := NewRateQuota(10)
	fmt.Println(q(4))
	fmt.Println(q(7))
	fmt.Println(q(0))
	fmt.Println(q(6))
	fmt.Println(q(1))

	fmt.Println("----------")

	//проверка ClampSum
	fmt.Println(ClampSum(0, 10, -5, 3, 15, 7))
	fmt.Println(ClampSum(0, 10))
	fmt.Println(ClampSum(-5, 5, -100, 100))
}
