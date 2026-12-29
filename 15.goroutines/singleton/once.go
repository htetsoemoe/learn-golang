// Struct Singleton Pattern and sync.once

package main
import (
	"fmt"
	"sync"
)

type database struct {
	connectionString string
}

var (
	instance *database
	once sync.Once // Using for 'Thread-safe'
)

// GetDatabaseInstance returns a database instance which create an instance in first times
// and later invocations return existing database instance
func GetDatabaseInstance() *database {
	once.Do(func() {
		fmt.Println("Creating single database instance...")
		instance = &database{
			connectionString: "postgresql://user:password@localhost:5432/test_db",
		}
	})
	return instance
}

func main() {
	var wg sync.WaitGroup

	// Try get database instance from multiple threads
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func ()  {
			defer wg.Done()
			db := GetDatabaseInstance()

			// Get all threads get same database instance
			fmt.Printf("DB instance address: %p\n", db)
		}()
	}

	wg.Wait()
}
