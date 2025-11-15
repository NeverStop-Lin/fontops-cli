package cli

import (
	"encoding/json"
	"fmt"
	"os"
)

// OutputJSON writes data to stdout as formatted JSON
func OutputJSON(data interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// OutputError writes an error in JSON format
func OutputError(err error) error {
	errorJSON := map[string]string{
		"error": err.Error(),
	}
	return OutputJSON(errorJSON)
}

// OutputMessage writes a simple message in JSON format
func OutputMessage(message string) error {
	msgJSON := map[string]string{
		"message": message,
	}
	return OutputJSON(msgJSON)
}

// FatalError prints an error and exits
func FatalError(err error) {
	if jsonErr := OutputError(err); jsonErr != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}
	os.Exit(1)
}

