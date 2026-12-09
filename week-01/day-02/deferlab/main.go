package main

import (
	"fmt"
	"time"
)

func measure(name string) func() {
	start := time.Now()

	return func() {
		fmt.Printf("%s took %v\n", name, time.Since(start))
	}
}

func slowWork() {
	defer measure("slowWork")()

	time.Sleep(50 * time.Millisecond)
}

func main() {
	// case 1 - должно быть напечатано case1: 10
	func() {
		x := 10
		defer fmt.Println("case1:", x)
		x = 42
	}()

	// case 2 - должно быть распечатано case2: 42
	func() {
		x := 10
		defer func() {
			fmt.Println("case2:", x)
		}()
		x = 42
	}()

	// case 3 - должно быть выведено 15
	c3 := func() (res int) {
		defer func() {
			res += 10
		}()
		return 5
	}

	fmt.Println("case3:", c3())

	// case 4 - должно быть выведено 5
	c4 := func() int {
		res := 5
		defer func() {
			res += 10
		}()
		return res
	}

	fmt.Println("case4:", c4())

	// LIFO in defer - будет выведено 3, 2, 1
	for i := 1; i <= 3; i++ {
		defer fmt.Println(i)
	}

	// часть 2 - трейсер времени
	// почему двойные скобки () () ? - первые вызывают measure, вторые нужны для вызова возвращенной mesure() функции
	slowWork()

}
