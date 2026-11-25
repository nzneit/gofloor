package pick

// Port returns the port for scheme.
func Port(scheme string) int {
	port := 0
	if scheme == "https" {
		port = 443
	} else {
		port = 80
	}
	return port
}
