package ir

import "testing"

func TestFrameStackPushPop(t *testing.T) {
	fs := NewFrameStack[int](4)
	defer ReleaseFrameStack(fs)
	slots := []int{1, 2, 3, 4}
	fs.Push(7, slots, 2)
	for i := range slots {
		slots[i] = 0
	}
	pc, stackLen := fs.Pop(slots)
	if pc != 7 || stackLen != 2 {
		t.Fatalf("Pop() = (%d,%d)", pc, stackLen)
	}
	if slots[0] != 1 || slots[3] != 4 {
		t.Fatalf("restored slots = %#v", slots)
	}
}

func TestFrameStackPoolSeparatesElementTypes(t *testing.T) {
	// Repeatedly alternate same-sized typed and boxed frames. The old pool key
	// ignored T and could panic on its next Get after an executor deoptimized.
	for i := 0; i < 100; i++ {
		a := NewFrameStack[int](1)
		a.Push(1, []int{42}, 0)
		ReleaseFrameStack(a)
		b := NewFrameStack[any](1)
		b.Push(2, []any{"boxed"}, 0)
		slots := make([]any, 1)
		b.Pop(slots)
		if slots[0] != "boxed" {
			t.Fatal(slots)
		}
		ReleaseFrameStack(b)
	}
}
