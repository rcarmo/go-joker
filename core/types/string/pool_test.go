package string

import (
	"strings"
	"sync"
	"testing"
)

func TestInternReusesStringPointer(t *testing.T) {
	p := Pool{}
	want := p.Intern("shared-value")
	inputs := []string{
		"shared-value",
		strings.Clone("shared-value"),
		"prefix-shared-value-suffix"[7:19],
		("shared-" + "value"),
	}

	for _, input := range inputs {
		if got := p.Intern(input); got != want {
			t.Fatalf("Intern(%q) returned %p; want cached pointer %p", input, got, want)
		}
	}
}

func TestInternWarmCacheDoesNotAllocate(t *testing.T) {
	p := Pool{}
	p.Intern("shared")
	input := strings.Clone("prefix-shared-suffix")[7:13]

	allocs := testing.AllocsPerRun(1000, func() {
		p.Intern(input)
	})
	if allocs != 0 {
		t.Fatalf("warm Intern allocated %v times; want 0", allocs)
	}
}

func TestInternIsConcurrent(t *testing.T) {
	p := Pool{}
	const goroutines = 128
	start := make(chan struct{})
	results := make(chan *string, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			<-start
			results <- p.Intern("shared")
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	var first *string
	for result := range results {
		if first == nil {
			first = result
		} else if result != first {
			t.Fatal("Intern returned different pointers concurrently")
		}
	}
}
