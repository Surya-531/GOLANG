package main

import (
	"errors"
	"fmt"
	"sync"
)

type Account struct {
	balance int
	mu      sync.RWMutex
}

// Deposit adds money (write-lock)
func (a *Account) Deposit(amount int) {
	a.mu.Lock()
	a.balance = a.balance + amount
	a.mu.Unlock()
}

// Withdraw removes money (write-lock)
func (a *Account) Withdraw(amount int) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.balance >= amount {
		a.balance = a.balance - amount
		return nil
	}
	return errors.New("Account balance not sufficient")
}

// Read-only getter (read-lock)
func (a *Account) GetBalance() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.balance
}

func main() {

	acc := Account{balance: 500}
	done := make(chan struct{})

	// Goroutine 1
	go func() {
		defer func() { done <- struct{}{} }()

		err := acc.Withdraw(200)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println("Successfully withdrawn 200")
	}()

	// Goroutine 2
	go func() {
		defer func() { done <- struct{}{} }()

		err := acc.Withdraw(500)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println("Successfully withdrawn 500")
	}()

	// Wait for both goroutines
	<-done
	<-done

	fmt.Println("Final Balance:", acc.GetBalance())
}
