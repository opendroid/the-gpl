package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Withdraw(amount int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if amount > a.balance {
		return false
	}
	a.balance -= amount
	return true
}

func main() {
	acct := &Account{balance: 100}
	var paid atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if acct.Withdraw(30) {
				paid.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println(paid.Load(), acct.balance)
}
