package forcetypeassert

// Name returns the "name" field of a decoded JSON object.
func Name(obj map[string]any) string {
	name := obj["name"].(string)
	return name
}
