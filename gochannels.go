package main

import "fmt"

func main() {

    // Channels
    numCh := make(chan int)
    oddToMerger := make(chan int)
    evenToSquarer := make(chan int)
    squareToMerger := make(chan int)
    mergerToPrinter := make(chan int)
    done := make(chan struct{})

    // Goroutines
    go counter(numCh)
    go oddEvenSplitter(numCh, oddToMerger, evenToSquarer)
    go squarer(evenToSquarer, squareToMerger)
    go merger(oddToMerger, squareToMerger, mergerToPrinter)
    go printer(mergerToPrinter, done)

    <-done
}

// -------------------------------------------------------------

func counter(out chan int) {
    for i := 0; i < 5; i++ {
        out <- i
    }
    close(out)
}

// -------------------------------------------------------------

func oddEvenSplitter(in chan int, odd chan int, even chan int) {
    for a := range in {
        if a%2 == 0 {
            even <- a
        } else {
            odd <- a
        }
    }
    close(odd)
    close(even)
}

// -------------------------------------------------------------

func squarer(in chan int, out chan int) {
    for a := range in {
        out <- a * a
    }
    close(out)
}

// -------------------------------------------------------------

func merger(oddIn chan int, evenIn chan int, out chan int) {
    oddOpen := true
    evenOpen := true

    for oddOpen || evenOpen {
        // Take from odd
        if oddOpen {
            a, ok := <-oddIn
            if !ok {
                oddOpen = false
            } else {
                out <- a
            }
        }

        // Take from even
        if evenOpen {
            a, ok := <-evenIn
            if !ok {
                evenOpen = false
            } else {
                out <- a
            }
        }
    }

    close(out)
}

// -------------------------------------------------------------

func printer(in chan int, done chan struct{}) {
    for a := range in {
        fmt.Println(a)
    }
    done <- struct{}{}
}
