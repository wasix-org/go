// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "funcdata.h"
#include "textflag.h"

#ifdef GOARCH_wasm32
#define MOVP MOVW
#define PTRSIZE 4
#define CGOCALLBACKSIZE 12
#else
#define MOVP MOVD
#define PTRSIZE 8
#define CGOCALLBACKSIZE 24
#endif

TEXT runtime·rt0_go(SB), NOSPLIT|NOFRAME|TOPFRAME, $0
	// save m->g0 = g0
	MOVP $runtime·g0(SB), runtime·m0+m_g0(SB)
	// save m0 to g0->m
	MOVP $runtime·m0(SB), runtime·g0+g_m(SB)
	// set g to g0
	MOVP $runtime·g0(SB), g
	CALLNORESUME runtime·check(SB)
#ifdef GOOS_js
	CALLNORESUME runtime·args(SB)
#endif
	CALLNORESUME runtime·osinit(SB)
	CALLNORESUME runtime·schedinit(SB)
	MOVP $runtime·mainPC(SB), 0(SP)
	CALLNORESUME runtime·newproc(SB)
	CALL runtime·mstart(SB) // WebAssembly stack will unwind when switching to another goroutine
	UNDEF

TEXT runtime·mstart(SB),NOSPLIT|TOPFRAME,$0
	CALL	runtime·mstart0(SB)
	RET // not reached

#ifdef GOARCH_wasm32
DATA  runtime·mainPC+0(SB)/4,$runtime·main(SB)
GLOBL runtime·mainPC(SB),RODATA,$4
#else
DATA  runtime·mainPC+0(SB)/8,$runtime·main(SB)
GLOBL runtime·mainPC(SB),RODATA,$8
#endif

TEXT runtime·gogo(SB), NOSPLIT, $0-PTRSIZE
	MOVP buf+0(FP), R0
	MOVP gobuf_g(R0), R1
	MOVP 0(R1), R2	// make sure g != nil
	MOVP R1, g
	MOVP gobuf_sp(R0), SP

	// Put target PC at -8(SP), wasm_pc_f_loop will pick it up
	Get SP
	I32Const $8
	I32Sub
	#ifdef GOARCH_wasm32
	I32Load gobuf_pc(R0)
	I64ExtendI32U
	#else
	I64Load gobuf_pc(R0)
	#endif
	I64Store $0

	MOVP gobuf_ctxt(R0), CTXT
	// clear to help garbage collector
	MOVP $0, gobuf_sp(R0)
	MOVP $0, gobuf_ctxt(R0)

	I32Const $1
	Return

// func mcall(fn func(*g))
// Switch to m->g0's stack, call fn(g).
// Fn must never return. It should gogo(&g->sched)
// to keep running g.
TEXT runtime·mcall(SB), NOSPLIT, $0-PTRSIZE
	// CTXT = fn
	MOVP fn+0(FP), CTXT
	// R1 = g.m
	MOVP g_m(g), R1
	// R2 = g0
	MOVP m_g0(R1), R2

	// save state in g->sched
	MOVP 0(SP), g_sched+gobuf_pc(g)     // caller's PC
	MOVP $fn+0(FP), g_sched+gobuf_sp(g) // caller's SP

	// if g == g0 call badmcall
	Get g
	Get R2
	I64Eq
	If
		JMP runtime·badmcall(SB)
	End

	// switch to g0's stack
	#ifdef GOARCH_wasm32
	I32Load (g_sched+gobuf_sp)(R2)
	I64ExtendI32U
	#else
	I64Load (g_sched+gobuf_sp)(R2)
	#endif
	I64Const $8
	I64Sub
	I32WrapI64
	Set SP

	// set arg to current g
	MOVP g, 0(SP)

	// switch to g0
	MOVP R2, g

	// call fn
	Get CTXT
	I32WrapI64
	#ifdef GOARCH_wasm32
	I32Load $0
	I64ExtendI32U
	#else
	I64Load $0
	#endif
	CALL

	Get SP
	I32Const $8
	I32Add
	Set SP

	JMP runtime·badmcall2(SB)

// func systemstack(fn func())
TEXT runtime·systemstack(SB), NOSPLIT, $0-PTRSIZE
	// R0 = fn
	MOVP fn+0(FP), R0
	// R1 = g.m
	MOVP g_m(g), R1
	// R2 = g0
	MOVP m_g0(R1), R2

	// if g == g0
	Get g
	Get R2
	I64Eq
	If
		// no switch:
		MOVP R0, CTXT

		Get CTXT
		I32WrapI64
		#ifdef GOARCH_wasm32
		I32Load $0
		I64ExtendI32U
		#else
		I64Load $0
		#endif
		JMP
	End

	// if g != m.curg
	Get g
	#ifdef GOARCH_wasm32
	I32Load m_curg(R1)
	I64ExtendI32U
	#else
	I64Load m_curg(R1)
	#endif
	I64Ne
	If
		CALLNORESUME runtime·badsystemstack(SB)
		CALLNORESUME runtime·abort(SB)
	End

	// switch:

	// save state in g->sched. Pretend to
	// be systemstack_switch if the G stack is scanned.
	MOVP $runtime·systemstack_switch(SB), g_sched+gobuf_pc(g)

	MOVP SP, g_sched+gobuf_sp(g)

	// switch to g0
	MOVP R2, g

	// make it look like mstart called systemstack on g0, to stop traceback
	#ifdef GOARCH_wasm32
	I32Load (g_sched+gobuf_sp)(R2)
	I64ExtendI32U
	#else
	I64Load (g_sched+gobuf_sp)(R2)
	#endif
	I64Const $8
	I64Sub
	Set R3

	MOVD $runtime·mstart(SB), 0(R3)
	MOVP R3, SP

	// call fn
	MOVP R0, CTXT

	Get CTXT
	I32WrapI64
	#ifdef GOARCH_wasm32
	I32Load $0
	I64ExtendI32U
	#else
	I64Load $0
	#endif
	CALL

	// switch back to g
	MOVP g_m(g), R1
	MOVP m_curg(R1), R2
	MOVP R2, g
	MOVP g_sched+gobuf_sp(R2), SP
	MOVP $0, g_sched+gobuf_sp(R2)
	RET

TEXT runtime·systemstack_switch(SB), NOSPLIT, $0-0
	RET

TEXT runtime·abort(SB),NOSPLIT|NOFRAME,$0-0
	UNDEF

TEXT runtime·asminit(SB), NOSPLIT, $0-0
	// No per-thread init.
	RET

// func setg(gg *g)
#ifdef GOARCH_wasm32
TEXT runtime·setg(SB), NOSPLIT, $0-4
#else
TEXT runtime·setg(SB), NOSPLIT, $0-8
#endif
	MOVP gg+0(FP), g
	RET

TEXT ·publicationBarrier(SB), NOSPLIT, $0-0
#ifdef GOARCH_wasm32
	AtomicFence
#endif
	RET

TEXT runtime·procyieldAsm(SB), NOSPLIT, $0-0 // FIXME
	RET

TEXT runtime·breakpoint(SB), NOSPLIT, $0-0
	UNDEF

// func switchToCrashStack0(fn func())
TEXT runtime·switchToCrashStack0(SB), NOSPLIT, $0-PTRSIZE
	MOVP fn+0(FP), CTXT	// context register
	MOVP	g_m(g), R2	// curm

	// set g to gcrash
	MOVP	$runtime·gcrash(SB), g	// g = &gcrash
	MOVP	R2, g_m(g)	// g.m = curm
	MOVP	g, m_g0(R2)	// curm.g0 = g

	// switch to crashstack
	#ifdef GOARCH_wasm32
	I32Load (g_stack+stack_hi)(g)
	I64ExtendI32U
	#else
	I64Load (g_stack+stack_hi)(g)
	#endif
	I64Const $(-4*8)
	I64Add
	I32WrapI64
	Set SP

	// call target function
	Get CTXT
	I32WrapI64
	#ifdef GOARCH_wasm32
	I32Load $0
	I64ExtendI32U
	#else
	I64Load $0
	#endif
	CALL

	// should never return
	CALL	runtime·abort(SB)
	UNDEF

// Called during function prolog when more stack is needed.
//
// The traceback routines see morestack on a g0 as being
// the top of a stack (for example, morestack calling newstack
// calling the scheduler calling newm calling gc), so we must
// record an argument size. For that purpose, it has no arguments.
TEXT runtime·morestack(SB), NOSPLIT, $0-0
	// R1 = g.m
	MOVP g_m(g), R1

	// R2 = g0
	MOVP m_g0(R1), R2

	// Set g->sched to context in f.
	NOP	SP	// tell vet SP changed - stop checking offsets
	MOVP 0(SP), g_sched+gobuf_pc(g)
	MOVP $8(SP), g_sched+gobuf_sp(g) // f's SP
	MOVP CTXT, g_sched+gobuf_ctxt(g)

	// Cannot grow scheduler stack (m->g0).
	Get g
	Get R2
	I64Eq
	If
		CALLNORESUME runtime·badmorestackg0(SB)
		CALLNORESUME runtime·abort(SB)
	End

	// Cannot grow signal stack (m->gsignal).
	Get g
	#ifdef GOARCH_wasm32
	I32Load m_gsignal(R1)
	I64ExtendI32U
	#else
	I64Load m_gsignal(R1)
	#endif
	I64Eq
	If
		CALLNORESUME runtime·badmorestackgsignal(SB)
		CALLNORESUME runtime·abort(SB)
	End

	// Called from f.
	// Set m->morebuf to f's caller.
	MOVP 8(SP), m_morebuf+gobuf_pc(R1)
	MOVP $16(SP), m_morebuf+gobuf_sp(R1) // f's caller's SP
	MOVP g, m_morebuf+gobuf_g(R1)

	// Call newstack on m->g0's stack.
	MOVP R2, g
	MOVP g_sched+gobuf_sp(R2), SP
	CALL runtime·newstack(SB)
	UNDEF // crash if newstack returns

// morestack but not preserving ctxt.
TEXT runtime·morestack_noctxt(SB),NOSPLIT,$0
	MOVP $0, CTXT
	JMP runtime·morestack(SB)

#ifdef GOARCH_wasm32
TEXT ·asmcgocall(SB), NOSPLIT, $0-12
	MOVW fn+0(FP), R0
	MOVW arg+4(FP), R1
	Get R1
	I32WrapI64
	Get R0
	I32WrapI64
	CallIndirect $0
	I64ExtendI32U
	Set R0
	MOVW R0, ret+8(FP)
	RET
#else
TEXT ·asmcgocall(SB), NOSPLIT, $0-0
	UNDEF
#endif

#define DISPATCH(NAME, MAXSIZE) \
	Get R0; \
	I64Const $MAXSIZE; \
	I64LeU; \
	If; \
		JMP NAME(SB); \
	End

#ifdef GOARCH_wasm32
TEXT ·reflectcall(SB), NOSPLIT, $0-28
	I32Load fn+4(FP)
	I64ExtendI32U
#else
TEXT ·reflectcall(SB), NOSPLIT, $0-48
	I64Load fn+8(FP)
#endif
	I64Eqz
	If
		CALLNORESUME runtime·sigpanic<ABIInternal>(SB)
	End

#ifdef GOARCH_wasm32
	MOVW frameSize+20(FP), R0
#else
	MOVW frameSize+32(FP), R0
#endif

	DISPATCH(runtime·call16, 16)
	DISPATCH(runtime·call32, 32)
	DISPATCH(runtime·call64, 64)
	DISPATCH(runtime·call128, 128)
	DISPATCH(runtime·call256, 256)
	DISPATCH(runtime·call512, 512)
	DISPATCH(runtime·call1024, 1024)
	DISPATCH(runtime·call2048, 2048)
	DISPATCH(runtime·call4096, 4096)
	DISPATCH(runtime·call8192, 8192)
	DISPATCH(runtime·call16384, 16384)
	DISPATCH(runtime·call32768, 32768)
	DISPATCH(runtime·call65536, 65536)
	DISPATCH(runtime·call131072, 131072)
	DISPATCH(runtime·call262144, 262144)
	DISPATCH(runtime·call524288, 524288)
	DISPATCH(runtime·call1048576, 1048576)
	DISPATCH(runtime·call2097152, 2097152)
	DISPATCH(runtime·call4194304, 4194304)
	DISPATCH(runtime·call8388608, 8388608)
	DISPATCH(runtime·call16777216, 16777216)
	DISPATCH(runtime·call33554432, 33554432)
	DISPATCH(runtime·call67108864, 67108864)
	DISPATCH(runtime·call134217728, 134217728)
	DISPATCH(runtime·call268435456, 268435456)
	DISPATCH(runtime·call536870912, 536870912)
	DISPATCH(runtime·call1073741824, 1073741824)
	JMP runtime·badreflectcall(SB)

#ifdef GOARCH_wasm32
#define CALLFN(NAME, MAXSIZE) \
TEXT NAME(SB), WRAPPER, $MAXSIZE-28; \
	NO_LOCAL_POINTERS; \
	MOVW stackArgsSize+12(FP), R0; \
	\
	Get R0; \
	I64Eqz; \
	Not; \
	If; \
		Get SP; \
		I32Load stackArgs+8(FP); \
		I32Load stackArgsSize+12(FP); \
		MemoryCopy; \
	End; \
	\
	MOVP fn+4(FP), CTXT; \
	Get CTXT; \
	I32WrapI64; \
	I32Load $0; \
	I64ExtendI32U; \
	CALL; \
	\
	I32Load stackRetOffset+16(FP); \
	I64ExtendI32U; \
	Set R0; \
	\
	MOVP stackArgsType+0(FP), RET0; \
	\
	I32Load stackArgs+8(FP); \
	I64ExtendI32U; \
	Get R0; \
	I64Add; \
	Set RET1; \
	\
	Get SP; \
	I64ExtendI32U; \
	Get R0; \
	I64Add; \
	Set RET2; \
	\
	I32Load stackArgsSize+12(FP); \
	I64ExtendI32U; \
	Get R0; \
	I64Sub; \
	Set RET3; \
	\
	CALL callRet<>(SB); \
	RET
#else
#define CALLFN(NAME, MAXSIZE) \
TEXT NAME(SB), WRAPPER, $MAXSIZE-48; \
	NO_LOCAL_POINTERS; \
	MOVW stackArgsSize+24(FP), R0; \
	\
	Get R0; \
	I64Eqz; \
	Not; \
	If; \
		Get SP; \
		I64Load stackArgs+16(FP); \
		I32WrapI64; \
		I64Load stackArgsSize+24(FP); \
		I32WrapI64; \
		MemoryCopy; \
	End; \
	\
	MOVD f+8(FP), CTXT; \
	Get CTXT; \
	I32WrapI64; \
	I64Load $0; \
	CALL; \
	\
	I64Load32U stackRetOffset+28(FP); \
	Set R0; \
	\
	MOVD stackArgsType+0(FP), RET0; \
	\
	I64Load stackArgs+16(FP); \
	Get R0; \
	I64Add; \
	Set RET1; \
	\
	Get SP; \
	I64ExtendI32U; \
	Get R0; \
	I64Add; \
	Set RET2; \
	\
	I64Load32U stackArgsSize+24(FP); \
	Get R0; \
	I64Sub; \
	Set RET3; \
	\
	CALL callRet<>(SB); \
	RET
#endif

// callRet copies return values back at the end of call*. This is a
// separate function so it can allocate stack space for the arguments
// to reflectcallmove. It does not follow the Go ABI; it expects its
// arguments in registers.
#ifdef GOARCH_wasm32
TEXT callRet<>(SB), NOSPLIT, $20-0
	NO_LOCAL_POINTERS
	MOVW RET0, 0(SP)
	MOVW RET1, 4(SP)
	MOVW RET2, 8(SP)
	MOVW RET3, 12(SP)
	MOVW $0,   16(SP)
	CALL runtime·reflectcallmove(SB)
	RET
#else
TEXT callRet<>(SB), NOSPLIT, $40-0
	NO_LOCAL_POINTERS
	MOVD RET0, 0(SP)
	MOVD RET1, 8(SP)
	MOVD RET2, 16(SP)
	MOVD RET3, 24(SP)
	MOVD $0,   32(SP)
	CALL runtime·reflectcallmove(SB)
	RET
#endif

CALLFN(·call16, 16)
CALLFN(·call32, 32)
CALLFN(·call64, 64)
CALLFN(·call128, 128)
CALLFN(·call256, 256)
CALLFN(·call512, 512)
CALLFN(·call1024, 1024)
CALLFN(·call2048, 2048)
CALLFN(·call4096, 4096)
CALLFN(·call8192, 8192)
CALLFN(·call16384, 16384)
CALLFN(·call32768, 32768)
CALLFN(·call65536, 65536)
CALLFN(·call131072, 131072)
CALLFN(·call262144, 262144)
CALLFN(·call524288, 524288)
CALLFN(·call1048576, 1048576)
CALLFN(·call2097152, 2097152)
CALLFN(·call4194304, 4194304)
CALLFN(·call8388608, 8388608)
CALLFN(·call16777216, 16777216)
CALLFN(·call33554432, 33554432)
CALLFN(·call67108864, 67108864)
CALLFN(·call134217728, 134217728)
CALLFN(·call268435456, 268435456)
CALLFN(·call536870912, 536870912)
CALLFN(·call1073741824, 1073741824)

TEXT runtime·goexit(SB), NOSPLIT|TOPFRAME, $0-0
	NOP // first PC of goexit is skipped
	CALL runtime·goexit1(SB) // does not return
	UNDEF

TEXT runtime·cgocallback(SB), NOSPLIT, $0-CGOCALLBACKSIZE
	UNDEF

#ifdef GOARCH_wasm32
TEXT runtime·wasmSignalOnG0(SB), NOSPLIT, $8-4
	MOVW sig+0(FP), R6
	MOVP g, R7
	MOVP g_m(g), R0
	MOVP m_g0(R0), R1
	MOVP R1, g
	MOVW R6, 0(SP)
	CALL runtime·wasmSignalDispatch(SB)
	MOVP R7, g
	RET

TEXT runtime·wasmCgocallbackForeign(SB), NOSPLIT, $16-12
	NO_LOCAL_POINTERS
	MOVW fn+0(FP), R6
	MOVW frame+4(FP), R7
	MOVW ctxt+8(FP), R8

	MOVP g_m(g), R0
	MOVP m_g0(R0), R1
	MOVP g_sched+gobuf_sp(R1), R2
	MOVP R2, 0(SP)
	MOVP SP, g_sched+gobuf_sp(R1)

	MOVP m_curg(R0), R3
	MOVP R3, g
	MOVP g_sched+gobuf_sp(R3), R4
	MOVP g_sched+gobuf_pc(R3), R5
	Get R4
	I64Const $8
	I64Sub
	Set R4
	MOVD R5, 0(R4)
	Get R4
	I64Const $16
	I64Sub
	I32WrapI64
	Set SP
	MOVP R6, 0(SP)
	MOVP R7, 4(SP)
	MOVP R8, 8(SP)
	CALL runtime·cgocallbackg(SB)

	MOVP 16(SP), R5
	MOVP R5, g_sched+gobuf_pc(g)
	Get SP
	I64ExtendI32U
	I64Const $24
	I64Add
	Set R4
	MOVP R4, g_sched+gobuf_sp(g)
	MOVP g_m(g), R0
	MOVP m_g0(R0), R1
	MOVP R1, g
	MOVP g_sched+gobuf_sp(R1), SP
	MOVP 0(SP), R2
	MOVP R2, g_sched+gobuf_sp(R1)
	RET
#endif

// gcWriteBarrier informs the GC about heap pointer writes.
//
// gcWriteBarrier does NOT follow the Go ABI. It accepts the
// number of bytes of buffer needed as a wasm argument
// (put on the TOS by the caller, lives in local R0 in this body)
// and returns a pointer to the buffer space as a wasm result
// (left on the TOS in this body, appears on the wasm stack
// in the caller).
TEXT gcWriteBarrier<>(SB), NOSPLIT, $0
	Loop
		// R3 = g.m
		MOVP g_m(g), R3
		// R4 = p
		MOVP m_p(R3), R4
		// R5 = wbBuf.next
		MOVP p_wbBuf+wbBuf_next(R4), R5

		// Increment wbBuf.next
		Get R5
		Get R0
		I64Add
		Set R5

		// Is the buffer full?
		Get R5
		#ifdef GOARCH_wasm32
		I32Load (p_wbBuf+wbBuf_end)(R4)
		I64ExtendI32U
		#else
		I64Load (p_wbBuf+wbBuf_end)(R4)
		#endif
		I64LeU
		If
			// Commit to the larger buffer.
			MOVP R5, p_wbBuf+wbBuf_next(R4)

			// Make return value (the original next position)
			Get R5
			Get R0
			I64Sub

			Return
		End

		// Flush
		CALLNORESUME runtime·wbBufFlush(SB)

		// Retry
		Br $0
	End

TEXT runtime·gcWriteBarrier1<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $4
#else
	I64Const $8
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier2<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $8
#else
	I64Const $16
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier3<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $12
#else
	I64Const $24
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier4<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $16
#else
	I64Const $32
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier5<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $20
#else
	I64Const $40
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier6<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $24
#else
	I64Const $48
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier7<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $28
#else
	I64Const $56
#endif
	Call	gcWriteBarrier<>(SB)
	Return
TEXT runtime·gcWriteBarrier8<ABIInternal>(SB),NOSPLIT,$0
#ifdef GOARCH_wasm32
	I64Const $32
#else
	I64Const $64
#endif
	Call	gcWriteBarrier<>(SB)
	Return

#ifdef GOARCH_wasm32
// Load one field from the dense resume entry for the synthetic PC at -8(SP).
// Entry zero is reserved, and every access must remain within the linker-sized
// table. Invalid continuation state traps before computing an address.
#define WASM32_RESUME_PC \
	Get SP; \
	I32Const $8; \
	I32Sub; \
	I32Load $0
#define WASM32_RESUME_FIELD(OFFSET) \
	WASM32_RESUME_PC; \
	I32Eqz; \
	If; \
		UNDEF; \
	End; \
	WASM32_RESUME_PC; \
	I32Const $runtime·wasmResumeTableLen(SB); \
	I32Load $0; \
	I32GeU; \
	If; \
		UNDEF; \
	End; \
	I32Const $runtime·wasmResumeTable(SB); \
	WASM32_RESUME_PC; \
	I32Const $const_wasmResumeEntrySize; \
	I32Mul; \
	I32Add; \
	I32Load $OFFSET
#endif

TEXT wasm_pc_f_loop(SB),NOSPLIT,$0
// Call the function for the current PC_F. Repeat until PAUSE != 0 indicates pause or exit.
// The WebAssembly stack may unwind, e.g. when switching goroutines.
// The Go stack on the linear memory is then used to jump to the correct functions
// with this loop, without having to restore the full WebAssembly stack.
// It is expected to have a pending call before entering the loop, so check PAUSE first.
	Get PAUSE
	I32Eqz
	If
	loop:
		Loop
		#ifdef GOARCH_wasm32
			// The synthetic PC indexes runtime.wasmResumeTable. Each entry
			// contains the resume block followed by the function table slot.
			WASM32_RESUME_FIELD(const_wasmResumeBlockOffset)
			WASM32_RESUME_FIELD(const_wasmResumeTableOffset)
		#else
			// Get PC_B & PC_F from -8(SP)
			Get SP
			I32Const $8
			I32Sub
			I32Load16U $0 // PC_B

			Get SP
			I32Const $8
			I32Sub
			I32Load $2 // PC_F
		#endif

			CallIndirect $0
			Drop

			Get PAUSE
			I32Eqz
			BrIf loop
		End
	End

	I32Const $0
	Set PAUSE

	Return

// wasm_pc_f_loop_export is like wasm_pc_f_loop, except that it takes a
// function table slot on the Wasm stack and stops on a normal return to that
// function (not while unwinding).
// This is for handling an wasmexport function when it needs to switch the
// stack.
TEXT wasm_pc_f_loop_export(SB),NOSPLIT,$0
	Get PAUSE
	I32Eqz
outer:
	If
		// R1 is whether a function return normally (0) or unwinding (1).
		// Start with unwinding.
		I32Const $1
		Set R1
	loop:
		Loop
		#ifdef GOARCH_wasm32
			// Map the current synthetic PC to its function table slot.
			WASM32_RESUME_FIELD(const_wasmResumeTableOffset)
			Tee R2
		#else
			// Get PC_F & PC_B from -8(SP)
			Get SP
			I32Const $8
			I32Sub
			I32Load $2 // PC_F
			Tee R2
		#endif

			Get R0
			I32Eq
			If // PC_F == R0, we're at the stop PC
				Get R1
				I32Eqz
				// Break if it is a normal return
				BrIf outer // actually jump to after the corresponding End
			End

		#ifdef GOARCH_wasm32
			WASM32_RESUME_FIELD(const_wasmResumeBlockOffset)
		#else
			Get SP
			I32Const $8
			I32Sub
			I32Load16U $0 // PC_B
		#endif

			Get R2 // PC_F
			CallIndirect $0
			Set R1 // save return/unwinding state for next iteration

			Get PAUSE
			I32Eqz
			BrIf loop
		End
	End

	I32Const $0
	Set PAUSE

	Return

TEXT wasm_export_lib(SB),NOSPLIT,$0
	UNDEF

TEXT runtime·pause(SB), NOSPLIT, $0-PTRSIZE
	MOVP newsp+0(FP), SP
	I32Const $1
	Set PAUSE
	RETUNWIND

// Called if a wasmexport function is called before runtime initialization
TEXT runtime·notInitialized(SB), NOSPLIT, $0
	MOVP $runtime·wasmStack+(m0Stack__size-16-8)(SB), SP
	I32Const $0 // entry PC_B
	Call runtime·notInitialized1(SB)
	Drop
	I32Const $0 // entry PC_B
	Call runtime·abort(SB)
	UNDEF
