package service

import "errors"

var ErrEndBeforeStart = errors.New("end date before start date")
var ErrTripOverlap = errors.New("trip dates overlap")
var ErrInvalidDate = errors.New("invalid date")
