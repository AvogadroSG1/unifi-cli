package validate

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Sentinel errors for input validation.
var (
	ErrRequired         = errors.New("is required")
	ErrInvalidMAC       = errors.New("invalid MAC address (expected aa:bb:cc:dd:ee:ff)")
	ErrInvalidPort      = errors.New("invalid port: must be a number")
	ErrPortOutOfRange   = errors.New("invalid port: must be 1-65535")
	ErrInvalidPortRange = errors.New("invalid port range: start must be less than end")
	ErrInvalidIP        = errors.New("invalid IP address")
	ErrNotAllowed       = errors.New("value not allowed")
)

var macRegex = regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`)

// Required checks that a value is non-empty.
func Required(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s: %w", name, ErrRequired)
	}

	return nil
}

// MAC validates a MAC address in aa:bb:cc:dd:ee:ff format.
func MAC(value string) error {
	if !macRegex.MatchString(value) {
		return fmt.Errorf("%q: %w", value, ErrInvalidMAC)
	}

	return nil
}

// CIDR validates a CIDR notation string (e.g. 192.168.1.0/24).
func CIDR(value string) error {
	_, _, err := net.ParseCIDR(value)
	if err != nil {
		return fmt.Errorf("invalid CIDR %q: %w", value, err)
	}

	return nil
}

// Port validates a port number string (1-65535).
func Port(value string) error {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%q: %w", value, ErrInvalidPort)
	}

	if n < 1 || n > 65535 {
		return fmt.Errorf("%d: %w", n, ErrPortOutOfRange)
	}

	return nil
}

// PortOrRange validates a port or port range string (e.g. "80" or "8000-8080").
func PortOrRange(value string) error {
	parts := strings.SplitN(value, "-", 2)

	if err := Port(parts[0]); err != nil {
		return err
	}

	if len(parts) == 2 {
		if err := Port(parts[1]); err != nil {
			return err
		}

		lo, _ := strconv.Atoi(parts[0]) //nolint:errcheck // Already validated by Port() above.
		hi, _ := strconv.Atoi(parts[1]) //nolint:errcheck // Already validated by Port() above.

		if lo >= hi {
			return fmt.Errorf("%q: %w", value, ErrInvalidPortRange)
		}
	}

	return nil
}

// IP validates an IP address string.
func IP(value string) error {
	if net.ParseIP(value) == nil {
		return fmt.Errorf("%q: %w", value, ErrInvalidIP)
	}

	return nil
}

// OneOfEach validates that every value is one of the allowed set.
func OneOfEach(name string, values, allowed []string) error {
	for _, value := range values {
		if !slices.Contains(allowed, value) {
			return fmt.Errorf("%s: %q is not one of %s: %w", name, value, strings.Join(allowed, ", "), ErrNotAllowed)
		}
	}

	return nil
}
