package helper

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

type AnyUuid struct{}

func (a AnyUuid) Match(v driver.Value) bool {
	uuidStr, ok := v.(string)
	if !ok {
		return false
	}
	_, err := uuid.Parse(uuidStr)

	return err == nil
}

func TestCompErrs(e error, exp error) error {
	if e.Error() != exp.Error() {
		return errors.New(fmt.Sprintf("Err (incompatible messages) -> \nWant: %q\nGot: %q\n", exp, e))
	}

	return nil
}
