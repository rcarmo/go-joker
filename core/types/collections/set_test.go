package collections

import (
	"bytes"
	"sync"
	"testing"

	coretypes "github.com/rcarmo/go-joker/v42/core/types"
)

func TestMapSetZeroValuePersistentMethods(t *testing.T) {
	zero := &MapSet{}
	empty := EmptySet()
	nonEmpty := empty.Conj(coretypes.MakeInt(1)).(*MapSet)

	if got := zero.Disjoin(coretypes.MakeInt(1)).(*MapSet); got.Count() != 0 {
		t.Fatalf("zero-value Disjoin count = %d, want 0", got.Count())
	}
	if got := zero.ToString(false); got != "#{}" {
		t.Fatalf("zero-value ToString = %q, want #{}", got)
	}
	if !zero.Equals(empty) {
		t.Fatal("zero-value set should equal EmptySet")
	}
	if !empty.Equals(zero) {
		t.Fatal("EmptySet should equal zero-value set")
	}
	if zero.Equals(nonEmpty) || nonEmpty.Equals(zero) {
		t.Fatal("zero-value set should not equal a non-empty set")
	}
	if got, want := zero.Hash(), empty.Hash(); got != want {
		t.Fatalf("zero-value Hash = %d, want %d", got, want)
	}

	var pprint, formatted bytes.Buffer
	zero.Pprint(&pprint, 0)
	zero.Format(&formatted, 0)
	if got := pprint.String(); got != "#{}" {
		t.Fatalf("zero-value Pprint = %q, want #{}", got)
	}
	if got := formatted.String(); got != "#{}" {
		t.Fatalf("zero-value Format = %q, want #{}", got)
	}
}

func TestMapSetZeroValueConcurrentConjAndReads(t *testing.T) {
	const workers = 8
	const iterations = 200

	set := &MapSet{}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	for worker := 0; worker < workers; worker++ {
		worker := worker
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				conjoined := set.Conj(coretypes.MakeInt(worker*iterations + i)).(*MapSet)
				if conjoined.Count() != 1 {
					t.Errorf("Conj count = %d, want 1", conjoined.Count())
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				_ = set.Count()
				_ = set.Seq().IsEmpty()
				_, _ = set.Get(coretypes.MakeInt(i))
				_ = set.Hash()
				_ = set.ToString(false)
			}
		}()
	}

	close(start)
	wg.Wait()
	if set.M != nil {
		t.Fatal("persistent Conj initialized the receiver's map")
	}
}
