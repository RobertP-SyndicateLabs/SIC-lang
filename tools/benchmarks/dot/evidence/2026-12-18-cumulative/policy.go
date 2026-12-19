package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
)

const (
	inputShape  = "input_shape"
	batchBudget = "batch_budget"
	rowRange    = "row_range"
)

func itemInt(v []any, i int) (int64, bool) {
	if i >= len(v) {
		return 0, false
	}
	raw, ok := v[i].(json.Number)
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	return n, err == nil
}

func eligibleRelease(capacity, numerator, denominator int64) (*big.Rat, bool) {
	if capacity < 0 || capacity > 512 || numerator < 0 || numerator > 6144 || denominator < 1 || denominator > 12 {
		return nil, false
	}
	requested := big.NewRat(numerator, denominator)
	remaining := new(big.Rat).Sub(big.NewRat(capacity, 1), requested)
	if remaining.Cmp(big.NewRat(3, 2)) < 0 {
		return new(big.Rat), true
	}
	return requested, true
}

func release(raw []byte) (*big.Rat, string) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var parsed any
	if err := decoder.Decode(&parsed); err != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, "invalid_json"
	}
	batch, ok := parsed.([]any)
	if !ok {
		return nil, inputShape
	}
	count, ok := itemInt(batch, 0)
	if !ok {
		return nil, inputShape
	}
	if count < 0 || count > 512 {
		return nil, batchBudget
	}
	quota, committed := big.NewRat(320, 1), new(big.Rat)
	for i := 1; i <= int(count); i++ {
		if i >= len(batch) {
			return nil, inputShape
		}
		row, ok := batch[i].([]any)
		if !ok {
			return nil, inputShape
		}
		capacity, a := itemInt(row, 0)
		numerator, b := itemInt(row, 1)
		denominator, c := itemInt(row, 2)
		if !(a && b && c) {
			return nil, inputShape
		}
		offered, accepted := eligibleRelease(capacity, numerator, denominator)
		if !accepted {
			return nil, rowRange
		}
		next := new(big.Rat).Add(committed, offered)
		if next.Cmp(quota) <= 0 {
			committed = next
		}
	}
	return committed, ""
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	total, denial := release(data)
	if denial != "" {
		fmt.Fprintln(os.Stderr, denial)
		os.Exit(1)
	}
	fmt.Println(total.String())
}
