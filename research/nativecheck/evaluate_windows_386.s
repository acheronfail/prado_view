#include "textflag.h"

// Cdecl float32 input; native inverse returns the clipped ADC byte in EAX.
TEXT ·inverseTemperature(SB), NOSPLIT, $4-12
	MOVL temperature+4(FP), AX
	MOVL AX, 0(SP)
	MOVL target+0(FP), AX
	CALL AX
	MOVL AX, ret+8(FP)
	RET

// Pure Delphi register predicate: EAX=object, EDX=feature index; returns EAX.
TEXT ·feature(SB), NOSPLIT, $0-16
	MOVL target+0(FP), SI
	MOVL object+4(FP), AX
	MOVL index+8(FP), DX
	CALL SI
	MOVL AX, ret+12(FP)
	RET

// Cdecl argument in the local stack slot. The interpolation result is ST(0);
// native ad711c consumes it and returns the truncated int64 in EDX:EAX.
TEXT ·evaluate(SB), NOSPLIT, $4-20
	MOVL raw+8(FP), AX
	MOVL AX, 0(SP)
	MOVL target+0(FP), AX
	CALL AX
	MOVL trunc+4(FP), AX
	CALL AX
	MOVL AX, ret+12(FP)
	MOVL DX, ret+16(FP)
	RET

// Delphi register callback: EAX=object, ECX=raw, [ESP+4]=double output.
// It returns with RET 4; restore our argument slot before the Go epilogue.
TEXT ·convertCallback(SB), NOSPLIT, $12-20
	LEAL 4(SP), DX
	MOVL DX, 0(SP)
	MOVL object+4(FP), AX
	MOVL raw+8(FP), CX
	MOVL target+0(FP), SI
	CALL SI
	SUBL $4, SP
	MOVL 4(SP), AX
	MOVL 8(SP), DX
	MOVL AX, ret+12(FP)
	MOVL DX, ret+16(FP)
	RET
