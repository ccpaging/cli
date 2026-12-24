package cli

import (
	"os"
	"testing"
)

func TestEnvRoot(t *testing.T) {
	a := NewApp("smith")
	a.Strict = false
	a.Root = &Command{
		Name: "",
		Flags: []*Flag{
			{
				Name: "johnson",
			},
		},
		Handle: func(args *Args) int {
			return 0
		},
	}

	want := "Hello"
	if err := os.Setenv("SMITH_JOHNSON", want); err != nil {
		t.Fatal(err.Error())
	}

	args, err := newArgs(a, a.Root, []string{""})
	if err != nil {
		t.Fatal(err.Error())
	}
	got := args.String("johnson")
	if want != got {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestEnvCommand(t *testing.T) {
	a := NewApp("smith")
	a.Strict = false
	a.AddCommand(&Command{
		Name: "johnson",
		Flags: []*Flag{
			{
				Name: "brown",
			},
		},
		Handle: func(args *Args) int {
			return 0
		},
	})

	want := "Hello"
	if err := os.Setenv("SMITH_JOHNSON_BROWN", want); err != nil {
		t.Fatal(err.Error())
	}

	args, err := newArgs(a, a.Commands[0], []string{""})
	if err != nil {
		t.Fatal(err.Error())
	}
	got := args.String("brown")
	if want != got {
		t.Fatalf("want %q, got %q", want, got)
	}
}
