package main

import (
	"fmt"
	"io"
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

		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Println("Error")
		}

		if (n > 0) && (err == nil) {
			break
		}
	}

	if err == nil {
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
	}

	// part 2

	var http_response int
	var http_err error

	for {
		fmt.Println("Enter HTTP Response code:")
		_, http_err = fmt.Scan(&http_response)

		if http_err == io.EOF {
			break
		} else if http_err != nil {
			fmt.Println("Error")
		} else {
			break
		}

	}

	if http_err == nil {
		switch {
		case http_response >= 100 && http_response <= 199:
			fmt.Printf("%d: Informational", http_response)
		case http_response >= 200 && http_response <= 299:
			fmt.Printf("%d: Success", http_response)
		case http_response >= 300 && http_response <= 399:
			fmt.Printf("%d: Redirection", http_response)
		case http_response >= 400 && http_response <= 499:
			fmt.Printf("%d: Client Error", http_response)
		case http_response >= 500 && http_response <= 599:
			fmt.Printf("%d: Server Error", http_response)
		default:
			fmt.Println("Wrong response code")
		}
	} else {
		fmt.Println("error occurred: cant determine HTTP response code")
	}
}
