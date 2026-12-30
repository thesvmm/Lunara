package service

import (
	"errors"
	"os/exec"
)

var errWindows = errors.New("services are not supported on Windows yet")

func detach(*exec.Cmd) {}

func terminate(int) error {
	return errWindows
}

func processCommand(int) (string, error) {
	return "", errWindows
}
