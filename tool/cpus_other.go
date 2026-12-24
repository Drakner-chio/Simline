//go:build !linux

package main

import "os/exec"

type cpuSet struct{}

func cpuGroups(int) []cpuSet { return nil }

func startOn(cmd *exec.Cmd, _ *cpuSet) error { return cmd.Start() }
