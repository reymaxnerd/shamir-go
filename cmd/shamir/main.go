package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/reymaxnerd/shamir-go"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: shamir split|combine|refresh")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "split":
		split(os.Args[2:])
	case "combine":
		combine()
	case "refresh":
		refresh(os.Args[2:])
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

func combine() {
	sc := bufio.NewScanner(os.Stdin)
	var shares []shamir.Share
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		s, err := shamir.DecodeShare(line)
		if err != nil {
			fmt.Println("bad share:", line)
			os.Exit(1)
		}
		shares = append(shares, s)
	}

	secret, err := shamir.CombineBytes(shares)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(string(secret))
}

func refresh(args []string) {
	fs := flag.NewFlagSet("refresh", flag.ExitOnError)
	t := fs.Int("t", 2, "threshold")
	fs.Parse(args)

	sc := bufio.NewScanner(os.Stdin)
	var shares []shamir.Share
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		s, err := shamir.DecodeShare(line)
		if err != nil {
			fmt.Println("bad share:", line)
			os.Exit(1)
		}
		shares = append(shares, s)
	}

	fresh, err := shamir.Refresh(shares, *t)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, s := range fresh {
		fmt.Println(shamir.EncodeShare(s))
	}
}
