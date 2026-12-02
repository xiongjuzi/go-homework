package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func addTen(a *int) {
	*a = *a + 10
}

func muiultiTwo(a []int) {
	for index, value := range a {
		a[index] = value * 2
	}
}

func goprint1(wait sync.WaitGroup) {
	wait.Add(1)
	defer wait.Done()
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			fmt.Println("i----  ", i)
		}
	}
}
func goprint2(wait sync.WaitGroup) {
	wait.Add(1)
	defer wait.Done()
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println("i----  ", i)
		}
	}

}

type Shape interface {
	Area()
	Perimeter()
}
type Rectangle struct {
	Length int
	Width  int
}

func (r *Rectangle) Area() {
	fmt.Println("Area of Rectangle is ", r.Length*r.Width)
}
func (r *Rectangle) Perimeter() {
	fmt.Println("Perimeter of Rectangle is ", 2*(r.Length+r.Width))
}

type Circle struct {
	Radius int
}

func (c *Circle) Area() {
	fmt.Println("Area of Circle is ", 3.14*float64(c.Radius)*float64(c.Radius))
}
func (c *Circle) Perimeter() {
	fmt.Println("Perimeter of Circle is ", 2*3.14*float64(c.Radius))
}

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeID int
}

// 打印雇员信息
func (e *Employee) PrintInfo() {
	fmt.Println("Employee Name is ", e.Name)
	fmt.Println("Employee Age is ", e.Age)
	fmt.Println("Employee ID is ", e.EmployeeID)
}

func product(nums chan int) {
	for i := 1; i <= 10; i++ {
		nums <- i
	}
}

func consumer(nums chan int) {
	for i := range nums {
		fmt.Println("Received ", i)
	}
}

var total uint64
var mu sync.Mutex

func mutexWorker() {
	for i := 0; i < 1000; i++ {
		mu.Lock()
		total++
		mu.Unlock()
	}

}

func worker(wg *sync.WaitGroup) {
	defer wg.Done()

	var i uint64
	for i = 0; i < 1000; i++ {
		atomic.AddUint64(&total, 1)
	}
}

func main() {

	/*var a int = 10
	addTen(&a)
	fmt.Println(a)*/
	/*
		arr := []int{1, 2, 3, 4, 5}
		muiultiTwo(arr)
		fmt.Println(arr)*/

	/*var wg sync.WaitGroup
	go goprint1(wg)
	go goprint2(wg)
	time.Sleep(3 * time.Second)
	wg.Wait()*/

	/*emp := Employee{
		Person: Person{
			Name: "Alice",
			Age:  25,
		},
		EmployeeID: 12345,
	}
	emp.PrintInfo()*/

	/*nums := make(chan int)
	defer close(nums)
	go product(nums)
	go consumer(nums)
	// 运行一定时间后退出
	time.Sleep(5 * time.Second)*/

	/*nums := make(chan int, 10)
	defer close(nums)
	go product(nums)
	go consumer(nums)
	// 运行一定时间后退出
	time.Sleep(5 * time.Second)*/

	/*for i := 0; i < 10; i++ {
		go mutexWorker()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("Total: ", total)*/

	/*	var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go worker(&wg)
		}
		wg.Wait()
		fmt.Println("Total: ", total)*/
}
