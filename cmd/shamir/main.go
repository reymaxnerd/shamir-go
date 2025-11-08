package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/reymaxnerd/shamir-go"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: shamir split")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "split":
		split(os.Args[2:])
	default:
		fmt.Println("unknown command", os.Args[1])
		os.Exit(1)
	}
}

func split(args []string) {
	fs := flag.NewFlagSet("split", flag.ExitOnError)
	t := fs.Int("t", 2, "threshold")
	n := fs.Int("n", 3, "number of shares")
	fs.Parse(args)

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	secret := strings.TrimSpace(string(data))

	shares, err := shamir.SplitBytes([]byte(secret), *t, *n)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, s := range shares {
		fmt.Println(shamir.EncodeShare(s))
	}
}
