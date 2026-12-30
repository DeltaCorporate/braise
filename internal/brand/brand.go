// Package brand is the single place where the product name lives on the Go side.
package brand

const (
	// Name is shown to humans.
	Name = "Braise"
	// Docs is the address of the guide.
	Docs = "https://deltacorporate.github.io/braise/"
	// Slug is used in file names, cookies and headers.
	Slug = "braise"
	// EnvPrefix starts every environment variable reserved by the product.
	EnvPrefix = "BRAISE_"
	// TokenPrefix makes leaked application tokens recognisable by scanners.
	TokenPrefix = "brs_"
)

// Version is set at build time with -ldflags.
var Version = "dev"
