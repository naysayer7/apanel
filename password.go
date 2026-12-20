package main

import (
	"apanel/internal/config"
	"bufio"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

func setPassword(args []string) error {
	const usage = "Usage: apanel set-password [password]"
	if len(args) > 1 {
		return errors.New(usage)
	}
	if len(args) == 1 {
		return config.ResetPassword(args[0])
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}
			return errors.New("no password provided; pass an empty line to set a blank password")
		}
		return config.ResetPassword(scanner.Text())
	}

	fmt.Fprint(os.Stderr, "New password (blank allows anyone to log in): ")
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	fmt.Fprint(os.Stderr, "Confirm password: ")
	confirmation, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	if string(password) != string(confirmation) {
		return errors.New("passwords do not match")
	}
	return config.ResetPassword(string(password))
}
