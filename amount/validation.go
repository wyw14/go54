package amount

import "errors"

var ErrInvalid = errors.New("invalid moneycalc value")

func Validate(e MoneyEntry) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
