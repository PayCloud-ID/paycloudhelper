package phjson

import (
	"github.com/bytedance/sonic"
)

var (
	// ConfigDefault is the default config of APIs, aiming at efficiency and safety.
	// It is set when the package loads, so the first calls of a process may run at the same moment.
	// Never set it to nil; use NewConfig(nil) to go back to the default.
	ConfigDefault = sonic.Config{}.Froze()
)

// ConfigureForAuditTrail freezes sonic with EscapeHTML disabled so string fields are not
// HTML-escaped after serialization, aligning with paycloudhelper's default audit JSON
// (encoding/json Encoder with SetEscapeHTML(false)). Call before pchelper.ConfigureAuditJSONMarshal(phjson.Marshal).
func ConfigureForAuditTrail() {
	NewConfig(&sonic.Config{EscapeHTML: false})
}

// NewConfig replaces the default configuration for sonic APIs.
// Call it only while the service starts, before other goroutines use this package: it takes no lock.
func NewConfig(config *sonic.Config) {
	if config == nil {
		rConfig := sonic.Config{}
		config = &rConfig
	}
	ConfigDefault = config.Froze()
}

// GetConfig returns the default configuration for sonic APIs.
func GetConfig() sonic.API {
	return ConfigDefault
}

// Marshal encodes the given data into a JSON byte slice using sonic.
func Marshal(v interface{}) ([]byte, error) {
	return GetConfig().Marshal(v)
}

// Unmarshal decodes the given JSON byte slice into the given interface using sonic.
func Unmarshal(data []byte, v interface{}) error {
	return GetConfig().Unmarshal(data, v)
}

// MarshalIndent encodes the given data into a JSON byte slice using sonic, with indentation.
func MarshalIndent(v interface{}, prefix, indent string) ([]byte, error) {
	return GetConfig().MarshalIndent(v, prefix, indent)
}
