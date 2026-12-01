//go:build cgo && !windows

package main

import "log"

func showStartupError(err error) {
	log.Print(err)
}
