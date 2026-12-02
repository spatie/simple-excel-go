package skeleton_test

import (
	"fmt"
	"testing"

	skeleton "github.com/spatie/package-skeleton-go"
)

func TestGreet(t *testing.T) {
	if got := skeleton.Greet("Spatie"); got != "Hello, Spatie!" {
		t.Fatalf("Greet = %q, want Hello, Spatie!", got)
	}
}

func ExampleGreet() {
	fmt.Println(skeleton.Greet("Freek"))
	// Output: Hello, Freek!
}
