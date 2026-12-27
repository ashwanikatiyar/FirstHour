// Command secrets makes the values that must never be written in code: a key to
// encrypt phone numbers, and the hash of a family's passphrase.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/passphrase"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/sealer"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "secrets:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("say what to make: phone-key or passphrase")
	}
	switch args[0] {
	case "phone-key":
		fmt.Println(sealer.NewSecret())
		return nil
	case "passphrase":
		phrase, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && phrase == "" {
			return fmt.Errorf("read the passphrase: %w", err)
		}
		hash, err := passphrase.Hash(strings.TrimSpace(phrase))
		if err != nil {
			return err
		}
		fmt.Println(hash)
		return nil
	}
	return fmt.Errorf("%q is not something this can make", args[0])
}
