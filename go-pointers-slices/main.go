package main

import "fmt"

type Config struct {
	Timeout int
}

func loadConfig(fromFile bool) *Config {
	if fromFile {
		return &Config{Timeout: 10}
	}
	return nil
}

type Counter struct {
	count int
}

func (c Counter) IncrementValue() {
	c.count++
	fmt.Println("within of method IncrementValue:", c.count)
}
func (c *Counter) IncrementPointer() {
	c.count++
}

func main() {
	array := [3]int{1, 2, 3}
	slice := []int{1, 2, 3}

	fmt.Println("array:", array, "len:", len(array))
	fmt.Println("slice", slice, "len:", len(slice), "cap:", cap(slice))

	modifyArray(array)
	modifySlice(slice)

	fmt.Println("array after modifyArray:", array)
	fmt.Println("slice after modifySlice:", slice)

	fmt.Println("\n--- append test ---")
	original := []int{1, 2, 3}
	fmt.Println("original before:", original, "len:", len(original), "cap:", cap(original))

	appendAndModify(&original)

	fmt.Println("original after appendAndModify:", original)

	fmt.Println("\n--- receiver test ---")
	counter := Counter{count: 0}
	counter.IncrementValue()
	fmt.Println("after IncrementValue:", counter.count)
	counter.IncrementPointer()
	fmt.Println("after IncrementPointer:", counter.count)

	fmt.Println("\n--- pointer test ---")
	cfg := loadConfig(true)
	if cfg == nil {
		fmt.Println("cfg is nil, using defaults")
		return
	}
	fmt.Println("timeout:", cfg.Timeout)
	fmt.Println("cfg.Timeout:", cfg.Timeout)

}

func appendAndModify(s *[]int) {
	*s = append(*s, 4)
	(*s)[0] = 777
}

func modifyArray(a [3]int) {
	a[0] = 999
}

func modifySlice(s []int) {
	s[0] = 999
}
