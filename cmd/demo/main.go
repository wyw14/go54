package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go54/amount"
	"example.com/go54/calculator"
)

func main() {
	v := amount.MoneyEntry{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := calculator.Process(context.Background(), []amount.MoneyEntry{v}, func(got amount.MoneyEntry) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
