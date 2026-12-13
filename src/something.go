// Package name must match the folder name ('src')
package src

import "fmt"

// CAPITAL letter at the start ('S' in Something) = PUBLIC (Exported).
// Other packages (like 'main') can see and call this function.
// Small letter at the start (e.g., 'something') = PRIVATE (Unexported).
// Only files inside the 'src' folder could use it.
func Something() {
	fmt.Println("Hello from my custom package!")
}

// Runs automatically as soon as 'src' is imported — runs BEFORE main's init() and main()
func init() {
	fmt.Println("src pacakage initialized")
}

// go run .   -> Runs the code right away without creating a permanent file.
//go build   -> Turns your whole project into a single runnable file named "golang" (or "golang.exe" on Windows).
//./golang   -> Runs that newly created "golang" file directly in the terminal.

