package main

import (
	"fmt"
	"strings"

	"github.com/ccpaging/cli"
)

func main() {
	demo := cli.NewApp("demo")
	demo.Brief = "Demo is a funky demonstation of cli capabilities."
	demo.Version = "stable"

	joinCmd := &cli.Command{
		Name:  "join",
		Brief: "merges the strings given",
		Usage: `[-s=] "a few" distinct strings`,
		Help:  `Lorem ipsum dolor sit amet amet sit todor...`,

		Flags: []*cli.Flag{
			{
				Name:  "separator",
				Short: "s",
				Usage: `--separator="."`,
				Help:  `Put some separating string between all the strings given.`,
			},
		},

		Examples: []*cli.Example{
			{
				Usecase:     `-s . "google" "com"`,
				Description: `Results in "google.com"`,
			},
		},

		Handle: Example_handler,
	}

	demo.AddCommand(joinCmd)
	demo.Run()
}

// Handler accepts a cli.Args object and returns an exitcode integer.
func Example_handler(args *cli.Args) int {
	var separator string
	if ok := args.Has("separator"); ok {
		separator = args.String("separator")
	}

	parts := strings.Split(separator, " ")
	if len(parts) > 1 {
		fmt.Println(strings.Join(parts[1:], parts[0]))
	} else if len(parts) == 1 {
		fmt.Println(parts[0])
	}

	return 0
}
