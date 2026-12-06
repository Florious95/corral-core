//go:build !unix

package agyname

import (
	"errors"
	"os"
)

func openOwned(string, bool, bool) (*os.File, error) {
	return nil, errors.New("native names unsupported")
}
