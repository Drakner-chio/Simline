package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type cpuSet [16]uint64

func affinity(trap uintptr, set *cpuSet) error {
	if _, _, e := syscall.RawSyscall(trap, 0, unsafe.Sizeof(*set), uintptr(unsafe.Pointer(set))); e != 0 {
		return e
	}
	return nil
}

// Splits the threads this process may use into n groups. Both threads of a core, and the cores of a processor, stay
// together as far as the numbers allow.
func cpuGroups(n int) []cpuSet {
	var all cpuSet
	if affinity(syscall.SYS_SCHED_GETAFFINITY, &all) != nil {
		return nil
	}
	type cpu struct{ socket, core, id int }
	topology := func(id int, name string) int {
		data, err := os.ReadFile(fmt.Sprintf("/sys/devices/system/cpu/cpu%d/topology/%s", id, name))
		v, bad := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil || bad != nil {
			return id
		}
		return v
	}
	var cpus []cpu
	for id := 0; id < len(all)*64; id++ {
		if all[id/64]&(1<<(id%64)) != 0 {
			cpus = append(cpus, cpu{topology(id, "physical_package_id"), topology(id, "core_id"), id})
		}
	}
	if len(cpus) < n {
		return nil
	}
	sort.Slice(cpus, func(a, b int) bool {
		x, y := cpus[a], cpus[b]
		if x.socket != y.socket {
			return x.socket < y.socket
		}
		if x.core != y.core {
			return x.core < y.core
		}
		return x.id < y.id
	})
	groups := make([]cpuSet, n)
	for i, c := range cpus {
		groups[i*n/len(cpus)][c.id/64] |= 1 << (c.id % 64)
	}
	return groups
}

// Starts cmd bound to the group: a process takes over the threads of the one that starts it, and the sim counts them.
func startOn(cmd *exec.Cmd, group *cpuSet) error {
	if group == nil {
		return cmd.Start()
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var before cpuSet
	if err := affinity(syscall.SYS_SCHED_GETAFFINITY, &before); err != nil {
		return cmd.Start()
	}
	if err := affinity(syscall.SYS_SCHED_SETAFFINITY, group); err != nil {
		return cmd.Start()
	}
	defer affinity(syscall.SYS_SCHED_SETAFFINITY, &before)
	return cmd.Start()
}
