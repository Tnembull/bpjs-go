package common

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// MetaData represents standard metadata returned in every BPJS response envelope.
type MetaData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UnmarshalJSON implements custom JSON unmarshaling to handle both string and integer/float 'code' fields.
func (m *MetaData) UnmarshalJSON(data []byte) error {
	var raw struct {
		Code    interface{} `json:"code"`
		Message string      `json:"message"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	m.Message = raw.Message

	switch v := raw.Code.(type) {
	case string:
		m.Code = strings.TrimSpace(v)
	case float64:
		m.Code = strconv.Itoa(int(v))
	case int:
		m.Code = strconv.Itoa(v)
	case nil:
		m.Code = ""
	default:
		m.Code = fmt.Sprintf("%v", v)
	}

	return nil
}

// IsSuccess returns true if the response metadata indicates a successful operation.
// In BPJS services, success is indicated by code "200", "1", "0", or "201".
func (m MetaData) IsSuccess() bool {
	switch m.Code {
	case "200", "1", "0", "201":
		return true
	default:
		return false
	}
}

// CodeInt returns the integer representation of the metadata code, or -1 if invalid.
func (m MetaData) CodeInt() int {
	if i, err := strconv.Atoi(m.Code); err == nil {
		return i
	}
	return -1
}
