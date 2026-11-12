//go:build amd64

#include "textflag.h"

// func cpuidLeaf(leaf uint32, out *[4]uint32)
// $0-16: leaf (4 bytes + 4 padding) en 0(FP), out (8 bytes) en 8(FP).
TEXT ·cpuidLeaf(SB), NOSPLIT, $0-16
	MOVL	leaf+0(FP), AX
	MOVL	$0, CX
	CPUID
	MOVQ	out+8(FP), SI
	MOVL	AX, 0(SI)
	MOVL	BX, 4(SI)
	MOVL	CX, 8(SI)
	MOVL	DX, 12(SI)
	RET
