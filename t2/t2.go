// package main

// Task 1
// func main() {
// 	for i := 1; i <= 15; i++ {
// 		switch {
// 		case i%15 == 0:
// 			fmt.Println("FizzBuzz ")
// 		case i%3 == 0:
// 			fmt.Println("Fizz ")
// 		case i%5 == 0:
// 			fmt.Println("Buzz ")
// 		default:
// 			fmt.Println(i, " ")
// 		}
// 	}
// 	fmt.Println()
// }

// Task 2
// func main() {
// 	func() {
// 		defer fmt.Print(1)
// 		defer fmt.Print(2)
// 		fmt.Print(3)
// 	}()
// 	fmt.Println()
// 	for i := range 4 {
// 		if i == 2 {
// 			continue
// 		}
// 		fmt.Print(i)
// 	}
// 	fmt.Println()
// 	for i, r := range "Go!" {
// 		fmt.Print(i, string(r), " ")
// 	}
// 	fmt.Println()
// }

// Task 3
// func safeDiv(a, b int) (int, int, error) {
// 	if b == 0 {
// 		return 0, 0, errors.New("division by zero")
// 	}
// 	return a / b, a % b, nil
// }
// func main() {
// 	inputs := [][2]int{{20, 4}, {36, 7}, {69, 0}}
// 	for _, in := range inputs {
// 		q, r, err := safeDiv(in[0], in[1])
// 		if err != nil {
// 			fmt.Printf("%d / %d -> error: %v\n", in[0], in[1], err)
// 			continue
// 		}
// 		fmt.Printf("%d / %d -> quotient=%d remainder=%d\n", in[0], in[1], q, r)
// 	}
// }

// Task 4
// func filter(nums []int, keep func(int) bool) []int {
// 	var out []int
// 	for _, n := range nums {
// 		if keep(n) {
// 			out = append(out, n)
// 		}
// 	}
// 	return out
// }
// func main() {
// 	nums := []int{3, 8, 12, 15, 4, 21, 10}
// 	evens := filter(nums, func(n int) bool { return n%2 == 0 })
// 	big := filter(nums, func(n int) bool { return n > 10 })
// 	none := filter(nums, func(n int) bool { return n > 100 })
// 	fmt.Println("even:", evens)
// 	fmt.Println("Bigger than 10:", big)
// 	fmt.Println("none:", none, none == nil)
// }

// Task 5
// func counter() (inc func() int, reset func()) {
// 	n := 0
// 	inc = func() int {
// 		n++
// 		return n
// 	}
// 	reset = func() {
// 		n = 0
// 	}
// 	return
// }
// func main() {
// 	inc, reset := counter()
// 	fmt.Println(inc())
// 	fmt.Println(inc())
// 	fmt.Println(inc())
// 	reset()
// 	fmt.Println(inc())
// }

// Task 6 Iasked AI don't know some codes
// func retry(times int, f func() error) error {
// 	var err error
// 	for attempt := 1; attempt <= times; attempt++ {
// 		if err = f(); err == nil {
// 			return nil
// 		}
// 		fmt.Printf("attempt %d failed: %v\n", attempt, err)
// 	}
// 	return fmt.Errorf("gave up after %d attempts: %w", times, err)
// }
// func main() {
// 	calls := 0
// 	flaky := func() error {
// 		calls++
// 		if calls < 3 {
// 			return errors.New("server busy")
// 		}
// 		return nil
// 	}
// 	fmt.Println("result:", retry(5, flaky))
// 	err := retry(2, func() error { return errors.New("connection refused") })
// 	fmt.Println("result:", err)
// }

// Task 7
// func timer(name string) func() {
// 	start := time.Now()
// 	return func() {
// 		fmt.Printf("%s took %v\n", name, time.Since(start).Round(time.Millisecond))
// 	}
// }
// func slowWork() {
// 	defer timer("slowWork")()
// 	time.Sleep(120 * time.Millisecond)
// 	fmt.Println("work done")
// }
// func main() {
// 	slowWork()
// }

// Task8
// func logged(name string, f func(int) int) func(int) int {
// 	return func(n int) int {
// 		result := f(n)
// 		fmt.Printf("%s(%d) = %d\n", name, n, result)
// 		return result
// 	}
// }
// func main() {
// 	square := logged("square", func(n int) int { return n * n })
// 	inc := logged("inc", func(n int) int { return n + 1 })
// 	fmt.Println("total:", square(inc(3)))
// }
