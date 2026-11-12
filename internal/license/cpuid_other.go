//go:build !amd64

package license

// En plataformas sin x86 no se puede ejecutar CPUID; sysinfo también devuelve
// una marca vacía allí, así que el HWID simplemente no coincidirá.
func cpuid(leaf uint32) (eax, ebx, ecx, edx uint32) { return 0, 0, 0, 0 }
