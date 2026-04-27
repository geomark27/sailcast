package build

// Version se inyecta en tiempo de compilación via ldflags.
// En builds locales (go build .) queda como "dev".
var Version = "dev"
