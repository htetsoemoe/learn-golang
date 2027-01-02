package main
import (
	"fmt"
	"runtime"
	"time"
)

func one() {
	time.Sleep( 1 * time.Second)
	fmt.Println("Goroutine one")
}

func two() {
	time.Sleep( 1 * time.Second)
	fmt.Println("Goroutine two")
}

func main() {
	go one()
	go two()

	fmt.Println("Number of CPUs:", runtime.NumCPU()) // the number of logical processors
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0)) // the number of Ps
	fmt.Println("Number of Goroutines:", runtime.NumGoroutine()) // the number of goroutines
}

/*
	GMP model
	G		Goroutine		Represents a task to execute. or The goroutines waiting to execute.
	M		Machine			Represents an OS thread. or The operation system thread that executes it.
	P		Processor		Provides resources required to execute Go code. or The scheduler resource that allows M to execute Go code.
*/	