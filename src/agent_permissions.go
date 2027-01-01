package main

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
)

// Separate the Win32 call from decoding so that both forms of a process
// token and OS failures can be tested without changing anyone's privileges.
func readWindowsElevation(query func(level, returned *uint32) error) (bool, error) {
	var elevated, returned uint32 // TOKEN_ELEVATION.TokenIsElevated is a DWORD.
	if err := query(&elevated, &returned); err != nil {
		return false, fmt.Errorf("GetTokenInformation(TokenElevation): %s", winErrorDetail(err))
	}
	if returned != 4 {
		return false, fmt.Errorf("GetTokenInformation(TokenElevation) trả %d byte, cần 4", returned)
	}
	return elevated != 0, nil
}

// Never include the command line, local path or text from a window in errors
// sent to the browser. A zero last-error is not an access-denied result.
func winErrorDetail(err error) string {
	var code syscall.Errno
	var exit *exec.ExitError
	switch {
	case errors.As(err, &code) && code != 0:
		return fmt.Sprintf("Win32 %d (%s)", uint32(code), code.Error())
	case errors.As(err, &exit):
		return fmt.Sprintf("mã thoát %d", exit.ExitCode())
	default:
		return "Windows không trả mã lỗi mở rộng"
	}
}

func describeWindowsFailure(operation string, cause error, elevated bool, err error) error {
	rights := "quyền thường"
	if err != nil {
		rights = err.Error()
	} else if elevated {
		rights = "Administrator"
	}
	return fmt.Errorf("%s thất bại · %s · %s", operation, winErrorDetail(cause), rights)
}
