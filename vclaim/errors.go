package vclaim

import "errors"

var (
	// ErrPesertaNotFound is returned when participant data is not found.
	ErrPesertaNotFound = errors.New("vclaim: peserta tidak ditemukan")
	// ErrRujukanNotFound is returned when referral data is not found.
	ErrRujukanNotFound = errors.New("vclaim: rujukan tidak ditemukan")
	// ErrSEPNotFound is returned when SEP data is not found.
	ErrSEPNotFound = errors.New("vclaim: sep tidak ditemukan")
	// ErrInvalidSEPRequest is returned when SEP creation parameters are invalid.
	ErrInvalidSEPRequest = errors.New("vclaim: invalid sep request")
)
