package os

import (
	"io"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	corert "github.com/rcarmo/go-joker/v42/core/runtime"
	coretypes "github.com/rcarmo/go-joker/v42/core/types"
	corecollections "github.com/rcarmo/go-joker/v42/core/types/collections"

	. "github.com/rcarmo/go-joker/v42/core"
)

func TestEnvironmentPreservesEmptyAndEqualsValues(t *testing.T) {
	t.Setenv("GO_JOKER_ENV_EMPTY", "")
	t.Setenv("GO_JOKER_ENV_EQUALS", "left=right=tail")
	values := env().(coretypes.Map)
	for key, want := range map[string]string{
		"GO_JOKER_ENV_EMPTY":  "",
		"GO_JOKER_ENV_EQUALS": "left=right=tail",
	} {
		ok, got := values.Get(coretypes.MakeString(key))
		if !ok || got.ToString(false) != want {
			t.Fatalf("environment %s = %#v, want %q", key, got, want)
		}
	}
}

func TestStartProcessReleasesChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix shell command")
	}
	pid := startProcess("sh", corecollections.EmptyArrayMap().Assoc(coretypes.MakeKeyword(STRINGS.Intern, "args"), corecollections.NewVectorFrom(coretypes.MakeString("-c"), coretypes.MakeString("exit 0"))).(coretypes.Map))
	if pid <= 0 {
		t.Fatalf("startProcess pid = %d", pid)
	}
	// Give the child a chance to exit; the important contract is that startProcess
	// has released its handle and does not require a later Wait to avoid leaks.
	time.Sleep(10 * time.Millisecond)
}

func TestStartProcessDefaultsToDiscardedOutput(t *testing.T) {
	if got := processOutputOrDiscard(nil); got != io.Discard {
		t.Fatalf("nil process output = %T, want io.Discard", got)
	}
}

func TestParseExecOptsHandlesPreInitStdin(t *testing.T) {
	const helper = "GO_JOKER_PREINIT_STDIN_HELPER"
	if os.Getenv(helper) == "1" {
		stdin, _, _ := GLOBAL_ENV.StdIO()
		if stdin != nil {
			t.Fatalf("pre-InitEnv stdin = %T, want Go nil", stdin)
		}
		if !GLOBAL_ENV.IsStdIn(stdin) {
			t.Fatal("pre-InitEnv Go nil was not recognized as standard input")
		}

		nilOpts := corecollections.EmptyArrayMap()
		nilOpts.Add(coretypes.MakeKeyword(STRINGS.Intern, "stdin"), stdin)
		_, _, got, _, _ := parseExecOpts(nilOpts)
		if got != Stdin {
			t.Fatalf("pre-InitEnv Go nil stdin = %T, want raw Stdin", got)
		}

		if GLOBAL_ENV.IsStdIn(NIL) {
			t.Fatal("Joker NIL was recognized as standard input")
		}
		jokerNilOpts := corecollections.EmptyArrayMap()
		jokerNilOpts.Add(coretypes.MakeKeyword(STRINGS.Intern, "stdin"), NIL)
		_, _, got, _, _ = parseExecOpts(jokerNilOpts)
		if got != nil {
			t.Fatalf("Joker NIL stdin = %T, want nil child input", got)
		}
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestParseExecOptsHandlesPreInitStdin$")
	cmd.Env = append(os.Environ(), helper+"=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pre-InitEnv helper failed: %v\n%s", err, output)
	}
}

func TestShUsesReboundStdIn(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix shell command")
	}

	const helper = "GO_JOKER_REBOUND_STDIN_HELPER"
	if os.Getenv(helper) != "1" {
		beforeIn, beforeOut, beforeErr := GLOBAL_ENV.StdIO()
		beforeConstantly := GLOBAL_ENV.CoreNamespace.Resolve("constantly").Value
		beforeArgs := GLOBAL_ENV.CoreNamespace.Resolve("*command-line-args*").Value

		cmd := exec.Command(os.Args[0], "-test.run=^TestShUsesReboundStdIn$")
		cmd.Env = append(os.Environ(), helper+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("rebound stdin helper failed: %v\n%s", err, output)
		}

		afterIn, afterOut, afterErr := GLOBAL_ENV.StdIO()
		for _, state := range []struct {
			name   string
			before coretypes.Object
			after  coretypes.Object
		}{
			{"stdin", beforeIn, afterIn},
			{"stdout", beforeOut, afterOut},
			{"stderr", beforeErr, afterErr},
			{"constantly", beforeConstantly, GLOBAL_ENV.CoreNamespace.Resolve("constantly").Value},
			{"command-line-args", beforeArgs, GLOBAL_ENV.CoreNamespace.Resolve("*command-line-args*").Value},
		} {
			if state.before == nil || state.after == nil {
				if state.before != nil || state.after != nil {
					t.Errorf("GLOBAL_ENV %s changed: %T -> %T", state.name, state.before, state.after)
				}
			} else if !state.before.Equals(state.after) {
				t.Errorf("GLOBAL_ENV %s changed: %s -> %s", state.name, state.before, state.after)
			}
		}
		return
	}

	GLOBAL_ENV.InitEnv(Stdin, io.Discard, io.Discard, nil)
	defaultIn, _, _ := GLOBAL_ENV.StdIO()
	if !GLOBAL_ENV.IsStdIn(defaultIn) {
		t.Fatal("InitEnv stdin is not recognized as standard input")
	}

	const input = "hello from rebound stdin\n"
	rebound := corert.MakeBufferedReader(strings.NewReader(input))
	GLOBAL_ENV.SetStdIO(rebound, corert.MakeIOWriter(io.Discard), corert.MakeIOWriter(io.Discard))
	if GLOBAL_ENV.IsStdIn(rebound) {
		t.Fatal("rebound *in* was incorrectly recognized as standard input")
	}

	opts := corecollections.EmptyArrayMap()
	opts.Add(coretypes.MakeKeyword(STRINGS.Intern, "stdin"), rebound)
	opts.Add(coretypes.MakeKeyword(STRINGS.Intern, "args"), corecollections.NewVectorFrom(coretypes.MakeString("-c"), coretypes.MakeString("cat")))
	result := execute("sh", opts).(coretypes.Map)
	ok, output := result.Get(coretypes.MakeKeyword(STRINGS.Intern, "out"))
	if !ok || output.ToString(false) != input {
		t.Fatalf("sh output = %v %q, want %q", ok, output, input)
	}
}

func TestNativeIntObjectPromotesOutsideNativeRange(t *testing.T) {
	got := nativeIntObject(math.MaxInt64)
	if math.MaxInt64 > int64(int(^uint(0)>>1)) {
		if got.GetType() != TYPE.BigInt {
			t.Fatalf("native int object type = %s, want BigInt", got.GetType().ToString(false))
		}
		return
	}
	if got.GetType() != TYPE.Int {
		t.Fatalf("native int object type = %s, want coretypes.Int", got.GetType().ToString(false))
	}
}

func TestNativeIntObjectKeepsSmallValuesAsInt(t *testing.T) {
	got := nativeIntObject(42)
	if !got.Equals(coretypes.MakeInt(42)) {
		t.Fatalf("native int object = %s, want 42", got.ToString(false))
	}
}
