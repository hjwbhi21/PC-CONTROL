//go:build !windows

package main

import "errors"

func platformPC() (PC, error) { return nil, errors.New("PC CONTROL host supports Windows only") }

func enableVT() bool { return true }
