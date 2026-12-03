package sitemap

// SetMaxBytes sets the byte limit of one file for a test, and returns a
// func that sets it back.
func SetMaxBytes(n int) func() {
	old := maxBytes
	maxBytes = n

	return func() { maxBytes = old }
}
