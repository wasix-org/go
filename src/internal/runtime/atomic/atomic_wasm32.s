// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm32

#include "textflag.h"

#define BEGIN_ALIGNED64 \
	Block; \
	Get R0; \
	I32WrapI64; \
	I32Const $7; \
	I32And; \
	BrIf $0

#define END_ALIGNED64 \
	RET; \
	End; \
	CALL ·panicUnaligned(SB); \
	UNDEF

TEXT ·Load(SB), NOSPLIT, $0-12
	MOVW ptr+0(FP), R0
	Get R0
	I32WrapI64
	I32AtomicLoad $0
	I64ExtendI32U
	Set R1
	MOVW R1, ret+8(FP)
	RET

TEXT ·Loadp(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·LoadAcq(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·LoadAcquintptr(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·Loaduintptr(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·Loaduint(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·Loadint32(SB), NOSPLIT, $0-12
	JMP ·Load(SB)

TEXT ·Load8(SB), NOSPLIT, $0-9
	MOVW ptr+0(FP), R0
	Get R0
	I32WrapI64
	I32AtomicLoad8U $0
	I64ExtendI32U
	Set R1
	MOVB R1, ret+8(FP)
	RET

TEXT ·Load64(SB), NOSPLIT, $0-16
	MOVW ptr+0(FP), R0
	BEGIN_ALIGNED64
	Get R0
	I32WrapI64
	I64AtomicLoad $0
	Set R1
	MOVD R1, ret+8(FP)
	END_ALIGNED64

TEXT ·LoadAcq64(SB), NOSPLIT, $0-16
	JMP ·Load64(SB)

TEXT ·Loadint64(SB), NOSPLIT, $0-16
	JMP ·Load64(SB)

TEXT ·Store(SB), NOSPLIT, $0-8
	MOVW ptr+0(FP), R0
	MOVW val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicStore $0
	RET

TEXT ·StoreRel(SB), NOSPLIT, $0-8
	JMP ·Store(SB)

TEXT ·StoreReluintptr(SB), NOSPLIT, $0-8
	JMP ·Store(SB)

TEXT ·Storeint32(SB), NOSPLIT, $0-8
	JMP ·Store(SB)

TEXT ·Storeuintptr(SB), NOSPLIT, $0-8
	JMP ·Store(SB)

TEXT ·StorepNoWB(SB), NOSPLIT, $0-8
	JMP ·Store(SB)

TEXT ·Store8(SB), NOSPLIT, $0-5
	MOVW ptr+0(FP), R0
	MOVB val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicStore8 $0
	RET

TEXT ·Store64(SB), NOSPLIT, $0-16
	MOVW ptr+0(FP), R0
	BEGIN_ALIGNED64
	MOVD val+8(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I64AtomicStore $0
	END_ALIGNED64

TEXT ·StoreRel64(SB), NOSPLIT, $0-16
	JMP ·Store64(SB)

TEXT ·Storeint64(SB), NOSPLIT, $0-16
	JMP ·Store64(SB)

TEXT ·Xadd(SB), NOSPLIT, $0-12
	MOVW ptr+0(FP), R0
	MOVW delta+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmwAdd $0
	Get R1
	I32WrapI64
	I32Add
	I64ExtendI32U
	Set R2
	MOVW R2, ret+8(FP)
	RET

TEXT ·Xadduintptr(SB), NOSPLIT, $0-12
	JMP ·Xadd(SB)

TEXT ·Xaddint32(SB), NOSPLIT, $0-12
	JMP ·Xadd(SB)

TEXT ·Xadd64(SB), NOSPLIT, $0-24
	MOVW ptr+0(FP), R0
	BEGIN_ALIGNED64
	MOVD delta+8(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I64AtomicRmwAdd $0
	Get R1
	I64Add
	Set R2
	MOVD R2, ret+16(FP)
	END_ALIGNED64

TEXT ·Xaddint64(SB), NOSPLIT, $0-24
	JMP ·Xadd64(SB)

TEXT ·Xchg(SB), NOSPLIT, $0-12
	MOVW ptr+0(FP), R0
	MOVW new+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmwXchg $0
	I64ExtendI32U
	Set R2
	MOVW R2, ret+8(FP)
	RET

TEXT ·Xchguintptr(SB), NOSPLIT, $0-12
	JMP ·Xchg(SB)

TEXT ·Xchgint32(SB), NOSPLIT, $0-12
	JMP ·Xchg(SB)

TEXT ·Xchg8(SB), NOSPLIT, $0-9
	MOVW ptr+0(FP), R0
	MOVB new+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmw8XchgU $0
	I64ExtendI32U
	Set R2
	MOVB R2, ret+8(FP)
	RET

TEXT ·Xchg64(SB), NOSPLIT, $0-24
	MOVW ptr+0(FP), R0
	BEGIN_ALIGNED64
	MOVD new+8(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I64AtomicRmwXchg $0
	Set R2
	MOVD R2, ret+16(FP)
	END_ALIGNED64

TEXT ·Xchgint64(SB), NOSPLIT, $0-24
	JMP ·Xchg64(SB)

TEXT ·Cas(SB), NOSPLIT, $0-17
	MOVW ptr+0(FP), R0
	MOVW old+4(FP), R1
	MOVW new+8(FP), R2
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	Get R2
	I32WrapI64
	I32AtomicRmwCmpxchg $0
	Get R1
	I32WrapI64
	I32Eq
	I64ExtendI32U
	Set R3
	MOVB R3, ret+16(FP)
	RET

TEXT ·CasRel(SB), NOSPLIT, $0-17
	JMP ·Cas(SB)

TEXT ·Casp1(SB), NOSPLIT, $0-17
	JMP ·Cas(SB)

TEXT ·Casuintptr(SB), NOSPLIT, $0-17
	JMP ·Cas(SB)

TEXT ·Casint32(SB), NOSPLIT, $0-17
	JMP ·Cas(SB)

TEXT ·Cas64(SB), NOSPLIT, $0-25
	MOVW ptr+0(FP), R0
	BEGIN_ALIGNED64
	MOVD old+8(FP), R1
	MOVD new+16(FP), R2
	Get R0
	I32WrapI64
	Get R1
	Get R2
	I64AtomicRmwCmpxchg $0
	Get R1
	I64Eq
	I64ExtendI32U
	Set R3
	MOVB R3, ret+24(FP)
	END_ALIGNED64

TEXT ·Casint64(SB), NOSPLIT, $0-25
	JMP ·Cas64(SB)

TEXT ·And(SB), NOSPLIT, $0-8
	MOVW ptr+0(FP), R0
	MOVW val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmwAnd $0
	Drop
	RET

TEXT ·Or(SB), NOSPLIT, $0-8
	MOVW ptr+0(FP), R0
	MOVW val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmwOr $0
	Drop
	RET

TEXT ·And8(SB), NOSPLIT, $0-5
	MOVW ptr+0(FP), R0
	MOVB val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmw8AndU $0
	Drop
	RET

TEXT ·Or8(SB), NOSPLIT, $0-5
	MOVW ptr+0(FP), R0
	MOVB val+4(FP), R1
	Get R0
	I32WrapI64
	Get R1
	I32WrapI64
	I32AtomicRmw8OrU $0
	Drop
	RET
