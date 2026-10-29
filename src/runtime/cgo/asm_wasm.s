// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT ·set_crosscall2(SB),NOSPLIT,$0-0
	MOVD	$_crosscall2_ptr(SB), R1
	MOVW	(R1), R1
	MOVD	$crosscall2(SB), R2
	MOVW	R2, (R1)
	RET

#ifndef GOARCH_wasm32
TEXT crosscall2(SB), NOSPLIT, $0
	UNDEF
#endif
