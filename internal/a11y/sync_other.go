//go:build !linux

package a11y

// En Windows los archivos se escriben al cerrar la memoria con "Expulsar".
func syncDisks() {}
