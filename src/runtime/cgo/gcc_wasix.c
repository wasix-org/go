// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

#include <pthread.h>
#include <stdlib.h>
#include "libcgo.h"

static pthread_cond_t runtime_init_cond = PTHREAD_COND_INITIALIZER;
static pthread_mutex_t runtime_init_mu = PTHREAD_MUTEX_INITIALIZER;
static int runtime_init_done;
static pthread_key_t pthread_g;

uintptr_t x_cgo_pthread_key_created;
void (*x_crosscall2_ptr)(void (*fn)(void *), void *, int, size_t);

static void (*cgo_traceback_function)(struct cgoTracebackArg*);
static void (*cgo_context_function)(struct cgoContextArg*);
static void (*cgo_symbolizer_function)(struct cgoSymbolizerArg*);

static void
pthread_key_destructor(void *g)
{
	if (x_crosscall2_ptr != NULL) {
		x_crosscall2_ptr(NULL, g, 0, 0);
	}
}

uintptr_t
_cgo_wait_runtime_init_done(void)
{
	void (*pfn)(struct cgoContextArg*);

	pthread_mutex_lock(&runtime_init_mu);
	while (runtime_init_done == 0) {
		pthread_cond_wait(&runtime_init_cond, &runtime_init_mu);
	}
	if (x_cgo_pthread_key_created == 0 && pthread_key_create(&pthread_g, pthread_key_destructor) == 0) {
		x_cgo_pthread_key_created = 1;
	}
	pthread_mutex_unlock(&runtime_init_mu);

	pfn = __atomic_load_n(&cgo_context_function, __ATOMIC_CONSUME);
	if (pfn != NULL) {
		struct cgoContextArg arg;
		arg.Context = 0;
		pfn(&arg);
		return arg.Context;
	}
	return 0;
}

int
x_cgo_notify_runtime_init_done(void *dummy __attribute__((unused)))
{
	pthread_mutex_lock(&runtime_init_mu);
	__atomic_store_n(&runtime_init_done, 1, __ATOMIC_RELEASE);
	pthread_cond_broadcast(&runtime_init_cond);
	pthread_mutex_unlock(&runtime_init_mu);
	return 0;
}

int
x_cgo_bindm(void *g)
{
	pthread_setspecific(pthread_g, g);
	return 0;
}

int
x_cgo_getstackbound(uintptr bounds[2])
{
	bounds[0] = 0;
	bounds[1] = 0;
	return 0;
}

int
x_cgo_setenv(char **arg)
{
	setenv(arg[0], arg[1], 1);
	return 0;
}

int
x_cgo_unsetenv(char **arg)
{
	unsetenv(arg[0]);
	return 0;
}

int
x_cgo_set_traceback_functions(struct cgoSetTracebackFunctionsArg *arg)
{
	__atomic_store_n(&cgo_traceback_function, arg->Traceback, __ATOMIC_RELEASE);
	__atomic_store_n(&cgo_context_function, arg->Context, __ATOMIC_RELEASE);
	__atomic_store_n(&cgo_symbolizer_function, arg->Symbolizer, __ATOMIC_RELEASE);
	return 0;
}

void (*(_cgo_get_traceback_function(void)))(struct cgoTracebackArg*)
{
	return __atomic_load_n(&cgo_traceback_function, __ATOMIC_CONSUME);
}

void (*(_cgo_get_context_function(void)))(struct cgoContextArg*)
{
	return __atomic_load_n(&cgo_context_function, __ATOMIC_CONSUME);
}

void (*(_cgo_get_symbolizer_function(void)))(struct cgoSymbolizerArg*)
{
	return __atomic_load_n(&cgo_symbolizer_function, __ATOMIC_CONSUME);
}

int
x_cgo_call_traceback_function(struct cgoTracebackArg *arg)
{
	void (*pfn)(struct cgoTracebackArg*) = _cgo_get_traceback_function();
	if (pfn != NULL) {
		pfn(arg);
	}
	return 0;
}

int
x_cgo_call_symbolizer_function(struct cgoSymbolizerArg *arg)
{
	void (*pfn)(struct cgoSymbolizerArg*) = _cgo_get_symbolizer_function();
	if (pfn != NULL) {
		pfn(arg);
	}
	return 0;
}
