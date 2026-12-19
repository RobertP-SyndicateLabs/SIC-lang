package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"time"
)

type workload struct {
	Base       string
	Credit     string
	Iterations int
}

func parse(s string) *big.Int {
	x, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return x
}

func run(w workload) string {
	start, credit := parse(w.Base), parse(w.Credit)
	balance := new(big.Int).Set(start)
	ceiling := new(big.Int).Add(start, new(big.Int).Mul(credit, big.NewInt(3)))
	cycle := new(big.Int).Mul(credit, big.NewInt(4))
	corrections := 0
	for i := 0; i < w.Iterations; i++ {
		balance.Add(balance, credit)
		if balance.Cmp(ceiling) > 0 {
			balance.Sub(balance, cycle)
			corrections++
		}
	}
	return balance.String() + "\n" + strconv.Itoa(corrections) + "\n"
}

func main() {
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var w workload
	if err = json.Unmarshal(raw, &w); err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 {
		fmt.Print(run(w))
		return
	}
	n, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatal(err)
	}
	var times []int64
	for i := -2; i < n; i++ {
		t := time.Now()
		got := run(w)
		ns := time.Since(t).Nanoseconds()
		if got != os.Args[2] {
			log.Fatal(got)
		}
		if i >= 0 {
			times = append(times, ns)
		}
	}
	if err = json.NewEncoder(os.Stdout).Encode(times); err != nil {
		log.Fatal(err)
	}
}
