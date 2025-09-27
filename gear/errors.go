package gear

import "errors"

var ErrGearAlreadyBought = errors.New("this gear already bought")
var ErrGearClassNotExists = errors.New("such gear not found")
