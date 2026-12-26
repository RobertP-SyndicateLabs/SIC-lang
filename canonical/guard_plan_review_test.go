package canonical

import (
	"fmt"
	"testing"
)

func TestPreparedGuardPrefixLimit(t *testing.T) {
	for _, op := range []string{OpAnd, OpOr} {
		for _, count := range []int{3, 4, 16, 17, 18} {
			t.Run(fmt.Sprintf("%s/%d", op, count), func(t *testing.T) {
				var chain *Expression
				for i := 0; i < count; i++ {
					left := &Expression{Kind: ReferenceExpression, Value: fmt.Sprintf("value%d", 2*i)}
					right := &Expression{Kind: ReferenceExpression, Value: fmt.Sprintf("value%d", 2*i+1)}
					comparison := &Expression{Kind: BinaryExpression, Operator: OpLess, Left: left, Right: right}
					if chain == nil {
						chain = comparison
					} else {
						chain = &Expression{Kind: BinaryExpression, Operator: op, Left: chain, Right: comparison}
					}
				}
				prepareGuardPlan(chain)
				names, prepared := chain.GuardNames()
				wantPrepared := count >= 4 && count <= 17
				if prepared != wantPrepared {
					t.Fatalf("prepared = %v, want %v", prepared, wantPrepared)
				}
				if !wantPrepared {
					return
				}
				if names.Len() != (count-1)*2 {
					t.Fatalf("prefix names = %d", names.Len())
				}
				for i := 0; i < names.Len(); i++ {
					if got, want := names.At(i), fmt.Sprintf("value%d", i); got != want {
						t.Fatalf("prefix name %d = %q, want %q", i, got, want)
					}
				}
			})
		}
	}
}
