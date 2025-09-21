package main

import (
	"fmt"
	"sync"
)

// worker: goroutine yg ngolah 1 angka
func worker(num int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()   //ngurangin wg.Add() supaya jadi 0 nanti di wg.wait()
	result := num * 2 //ngeproses angka dikali 2
	out <- result     // nambahin result ke channel out
}

// fanIn: kumpulin semua hasil ke slice
func fanIn(out chan int, count int) []int {
	results := make([]int, 0, count) //bikin slice buat nampung hasil kerjaan go routine dari out channel
	for i := 0; i < count; i++ {
		results = append(results, <-out)
	} //
	return results
}

func main() {
	numbers := []int{2, 10, 5, 7, 9}
	// len(numbers) == 5

	fmt.Println("Angka awal:", numbers)

	out := make(chan int, len(numbers)) // kapasitas channel nanti jadi 5 len(numbers) == 5
	var wg sync.WaitGroup               // initialize waitgroup

	// fan-out: tiap angka diproses di goroutine
	for _, n := range numbers {
		wg.Add(1)
		go worker(n, out, &wg)
	}

	// nunggu semua goroutine kelar
	wg.Wait()
	close(out) //ini buat nutupin channel

	//nanti variable out itu isinya list data-data yang udah diproses dikali 2

	// fan-in: gabungin hasil
	results := fanIn(out, len(numbers)) //fungsinya buat ngambil data-data yang udah diproses ke channel (yang kapasitasnya )

	fmt.Println("Hasil proses:", results)
}
