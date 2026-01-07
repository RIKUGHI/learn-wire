package main

//go:generate go run github.com/google/wire/cmd/wire
func main() {
	// Wire everything up
	http := InitializeService()

	http.SetupAndServe()
}
