//go:build amd64

package license

// cpuidLeaf escribe en out[0..3] los registros EAX..EDX de CPUID(leaf).
//
//go:noescape
func cpuidLeaf(leaf uint32, out *[4]uint32)

func cpuid(leaf uint32) (eax, ebx, ecx, edx uint32) {
	var out [4]uint32
	cpuidLeaf(leaf, &out)
	return out[0], out[1], out[2], out[3]
}
