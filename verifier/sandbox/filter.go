//go:build linux

package sandbox

import (
	"encoding/binary"
	"errors"
	"os"
	"runtime"
	"syscall"
)

// The kernel hands a crash to the crash handler of the host, which often runs as
// root and is outside of every limit set here. It leaves the handler out only if
// the limit for core files is 1 byte; with 0, which many tests set themselves,
// it still starts it. So this process takes the limit of 1 byte, every program
// inherits it, and a filter answers a request to change it with success and does
// nothing. This also keeps a signing key in this process out of core files.
func limitCore() error {
	if syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{Cur: 1, Max: 1}) != nil {
		return errors.New("sandbox: the limit for core files has to be 1 byte, and this process may not set it")
	}
	return nil
}

// Numbers from the headers of the kernel.
type numbers struct{ architecture, setrlimit, prlimit64 uint32 }

var known = map[string]numbers{
	"amd64": {0xc000003e, 160, 302},
	"arm64": {0xc00000b7, 164, 261},
}

// filter is a program for the kernel's seccomp. The data that it reads begin with
// the number of the call and the architecture; the arguments follow from byte 16
// with 8 bytes each. A jump names how many steps it leaves out.
func filter(n numbers) []byte {
	const (
		load, equal, atLeast, result = 0x20, 0x15, 0x35, 0x06
		allow                        = 0x7fff0000
		answer                       = 0x00050000 // without running the call, with the low 16 bits as its error
		x32                          = 0x40000000 // in the numbers of a third set of calls on x86-64
	)
	var program []byte
	for _, s := range []struct {
		code     uint16
		yes, not uint8
		value    uint32
	}{
		{load, 0, 0, 4},
		{equal, 0, 14, n.architecture}, // else 16: other calls could go around the filter
		{load, 0, 0, 0},
		{atLeast, 12, 0, x32},      // then 16
		{equal, 7, 0, n.setrlimit}, // then 12
		{equal, 0, 8, n.prlimit64}, // else 14
		{load, 0, 0, 32},           // 6: without new limits, prlimit64 only reads
		{equal, 0, 2, 0},           // else 10
		{load, 0, 0, 36},
		{equal, 4, 0, 0},                                // then 14
		{load, 0, 0, 24},                                // 10
		{equal, 3, 2, syscall.RLIMIT_CORE},              // then 15, else 14
		{load, 0, 0, 16},                                // 12
		{equal, 1, 0, syscall.RLIMIT_CORE},              // then 15, else 14
		{result, 0, 0, allow},                           // 14
		{result, 0, 0, answer},                          // 15
		{result, 0, 0, answer | uint32(syscall.ENOSYS)}, // 16
	} {
		program = binary.LittleEndian.AppendUint16(program, s.code)
		program = append(program, s.yes, s.not)
		program = binary.LittleEndian.AppendUint32(program, s.value)
	}
	return program
}

// filterFile holds the filter for Bubblewrap, which reads it to the end.
func filterFile() (*os.File, error) {
	n, ok := known[runtime.GOARCH]
	if !ok {
		return nil, errors.New("sandbox: no filter for this kind of processor")
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, errors.New("sandbox: cannot open a pipe")
	}
	_, err = w.Write(filter(n)) // it fits into the pipe
	if err = errors.Join(err, w.Close()); err != nil {
		_ = r.Close()
		return nil, errors.New("sandbox: cannot write the filter")
	}
	return r, nil
}
