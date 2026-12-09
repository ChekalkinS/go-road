package main

import (
	"errors"
	"fmt"
	"strconv"
)

func SafeDiv(a, b int64) (int64, error) {

	if b == 0 {
		return 0, errors.New("division by zero")
	}

	return (a / b), nil
}

func SplitMoney(kopecks int64) (rub int64, kop int64) {
	return kopecks / 100, kopecks % 100
}

func ParsePositiveInt(s string) (int64, error) {
	res, err := strconv.ParseInt(s, 10, 64)

	if err != nil {
		return 0, err
	}

	if res <= 0 {
		return 0, errors.New("number must be > 0")
	}

	return res, err
}

func main() {
	ans, err := SafeDiv(10, 3)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = SafeDiv(-7, 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = SafeDiv(5, 0)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	fmt.Println(SplitMoney(1250))
	fmt.Println(SplitMoney(50))
	fmt.Println(SplitMoney(-150))
	fmt.Println(SplitMoney(-50))
	fmt.Println(SplitMoney(0))

	ans, err = ParsePositiveInt("42")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = ParsePositiveInt("0")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = ParsePositiveInt("-7")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = ParsePositiveInt("abc")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

	ans, err = ParsePositiveInt("")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(ans)
	}

}
