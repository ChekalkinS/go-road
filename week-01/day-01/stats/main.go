package main

import (
	"fmt"
	"math"
)

func main() {
	// part 1
	var n int64
	var err error

	var min int64 = math.MaxInt64
	var max int64 = math.MinInt64
	var sum int64 = 0
	var even_count int64 = 0
	var odd_count int64 = 0

	for {
		fmt.Println("Enter n:")
		_, err = fmt.Scan(&n)

		if err != nil {
			fmt.Println("Error")
		}

		if (n > 0) && (err == nil) {
			break
		}
	}

	var i int64
	var x int64
	var err_cyc error

	for i = 0; i < n; i++ {

		_, err_cyc = fmt.Scan(&x)

		if err_cyc != nil {
			fmt.Printf("Error during reading value: %d\n", i)
			break
		}

		sum += x

		if x > max {
			max = x
		}

		if x < min {
			min = x
		}

		if x%2 == 0 {
			even_count++
		} else {
			odd_count++
		}
	}
	if err_cyc == nil {
		fmt.Printf("Min: %d\n", min)
		fmt.Printf("Max: %d\n", max)
		fmt.Printf("Sum: %d\n", sum)
		fmt.Printf("Even numbers: %d\n", even_count)
		fmt.Printf("Odd numbers: %d\n", odd_count)
	} else {
		fmt.Println("Cant write stats - error occurred")
	}

	// part 2

	var http_response int

	fmt.Println("Enter HTTP Response code:")

	fmt.Scan(&http_response)

	res_first_digit := http_response / 100

	switch res_first_digit {
	case 1:
		fmt.Printf("%d: Informational", http_response)
	case 2:
		fmt.Printf("%d: Success", http_response)
	case 3:
		fmt.Printf("%d: Redirection", http_response)
	case 4:
		fmt.Printf("%d: Client Error", http_response)
	case 5:
		fmt.Printf("%d: Server Error", http_response)
	default:
		fmt.Println("Wrong response code")
	}

}
