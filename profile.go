//go:build profile

package main

import (
	"errors"
	"os"
	"runtime"
	"runtime/pprof"
)

func runCLI(args []string) (err error) {
	if path := os.Getenv("LLM_USAGE_ALLOCPROFILE"); path != "" {
		f, openErr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if openErr != nil {
			return openErr
		}
		defer func() {
			runtime.GC()
			err = errors.Join(err, pprof.Lookup("allocs").WriteTo(f, 0), f.Close())
		}()
	}
	if path := os.Getenv("LLM_USAGE_CPUPROFILE"); path != "" {
		f, openErr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if openErr != nil {
			return openErr
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			f.Close()
			return err
		}
		defer func() {
			pprof.StopCPUProfile()
			err = errors.Join(err, f.Close())
		}()
	}
	return run(args)
}
