//go:build !darwin || !cgo

package main

const ocrSupported = false

func ocrLines(img []byte) []string { return nil }
