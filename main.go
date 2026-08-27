package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageLine = "usage: roman [--to roman|int] VALUE"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("roman", flag.ContinueOnError)
	fs.SetOutput(stderr)
	target := fs.String("to", "roman", "output format: roman or int")
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageLine)
		fs.PrintDefaults()
	}
	if err := fs.Parse(orderedArgs(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "expected exactly one value")
		fs.Usage()
		return 2
	}
	switch strings.ToLower(*target) {
	case "roman":
		value, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "roman: invalid integer %q\n", fs.Arg(0))
			return 1
		}
		out, err := IntToRoman(value)
		if err != nil {
			fmt.Fprintf(stderr, "roman: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, out)
		return 0
	case "int":
		value, err := RomanToInt(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "roman: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, value)
		return 0
	default:
		fmt.Fprintf(stderr, "roman: unknown output format %q\n", *target)
		return 2
	}
}

func orderedArgs(args []string) []string {
	var flags []string
	var positional []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--to" || arg == "-to":
			flags = append(flags, arg)
			if index+1 < len(args) {
				flags = append(flags, args[index+1])
				index++
			}
		case strings.HasPrefix(arg, "--to=") || strings.HasPrefix(arg, "-to="):
			flags = append(flags, arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) > 0 {
		flags = append(flags, "--")
	}
	return append(flags, positional...)
}
