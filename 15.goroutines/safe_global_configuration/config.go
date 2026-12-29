package main
import(
	"fmt"
	"sync"
)

// Go controls visibility by package, not by struct, function, or goroutine.
type Config struct {
	apiKey string // Package Private Field 
	debugMode bool // Package Private Field 
}

var (
	safeConfigInstance *Config
	safeConfigOnce sync.Once
)

// Getter method for API Key
func (c *Config) GetAPIKey() string {
	return c.apiKey
}

// Getter method for Debug Mode
func (c *Config) GetDebugMode() bool {
	return c.debugMode
}

func GetSafeConfig() *Config {
	safeConfigOnce.Do(func() {
		fmt.Println(("Loading safe configuration..."))
		safeConfigInstance = &Config{
			apiKey: "ABCDEFG1234567",
			debugMode: true,
		}
	})
	return safeConfigInstance
}

func main() {
	cfg := GetSafeConfig()

	// Using getter method is a safety approach
	fmt.Println("API Ky:", cfg.GetAPIKey())
	fmt.Println("Debug Mode:", cfg.GetDebugMode())
}