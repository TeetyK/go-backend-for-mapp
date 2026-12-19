package repositories

import "fmt"
import "math/rand"

// randID generates a small mock id used by in-memory repositories.
func randID() string {
	return fmt.Sprintf("%d", rand.Intn(1000000))
}
