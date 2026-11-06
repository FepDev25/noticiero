package platform

import (
	"errors"
	"net/url"
	"os/exec"
)

func ValidateOriginal(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return errors.New("el enlace debe ser una URL http o https válida")
	}
	return nil
}

func OpenOriginal(raw string) error {
	if err := ValidateOriginal(raw); err != nil {
		return err
	}
	cmd := exec.Command("xdg-open", raw)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
