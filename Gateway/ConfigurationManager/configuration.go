package ConfigurationManager

import (
	"encoding/json"
	"fmt"
	"os"
)

type Configuration struct {
	Server struct {
		Port    int `json:"port"`
		Timeout int `json:"timeout"`
	} `json:"server"`
	API struct {
		BaseURL string `json:"baseUrl"`
	} `json:"api"`
	Logging struct {
		Level string `json:"level"`
	} `json:"logging"`
}

func GetConfiguration() *Configuration {
	return ensureLoad()
}

// EnsureLoad tries to load the configuration by calling LoadConfig.
// If the configuration file cannot be loaded or parsed correctly, the function
// will panic with a detailed error message. This function is typically used
// during application initialization to guarantee that the configuration is
// available and valid.
func ensureLoad() *Configuration {
	var config, err = loadConfig("./Gateway/development-config.json")
	if err != nil {
		panic(fmt.Sprintf("Fatal error: Failed to load configuration file: %v", err))
	} else {
		return config
	}
}

// Tries to load configuration file for specified filename.
// Tries to load configuration file, panics if unsuccessful.
// Attempts to open and decode a JSON configuration file specified by the filename.
// It returns a Configuration struct on success, or an error if the file cannot be opened
// or decoded.
//
// Parameters:
//   - filename: The path to the configuration file.
//
// Returns:
//   - *Configuration: The parsed configuration data.
//   - error: An error message if the file could not be opened or the JSON could not be decoded.
func loadConfig(filename string) (*Configuration, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("could not open config file: %w", err)
	}
	defer file.Close()

	var config Configuration
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("could not decode config JSON: %w", err)
	}

	return &config, nil
}
