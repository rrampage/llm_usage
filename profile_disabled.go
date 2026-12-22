//go:build !profile

package main

func runCLI(args []string) error {
	return run(args)
}
