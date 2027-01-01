package main

import (
	"context"
	"errors"
)

type nativeDesktop struct{}

func (nativeDesktop) Inspect(context.Context) (screen, error) {
	return screen{}, errors.New("Cần Windows 11 để đọc cửa sổ.")
}
func (nativeDesktop) Execute(context.Context, agentAction, screen) (string, error) {
	return "", errors.New("Điều khiển máy chỉ hỗ trợ Windows.")
}
func watchEscape(context.Context, func()) {}
func agentFreeVRAM(context.Context) int   { return 0 }
