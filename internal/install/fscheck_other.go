//go:build !linux

package install

// CheckFS solo se comprueba en Linux por ahora.
func CheckFS(root string) string { return "" }
