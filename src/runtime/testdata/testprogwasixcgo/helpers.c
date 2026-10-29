#include "helpers.h"

#include <errno.h>
#include <pthread.h>
#include <sched.h>
#include <signal.h>
#include <time.h>

extern int goCallback(int);

static _Thread_local int thread_value;
static volatile sig_atomic_t cont_count;

static void
inherited_cont_handler(int sig)
{
	(void)sig;
	cont_count++;
}

__attribute__((constructor)) static void
install_inherited_signal_dispositions(void)
{
	struct sigaction action = {.sa_handler = inherited_cont_handler, .sa_flags = SA_RESTART};
	sigemptyset(&action.sa_mask);
	sigaddset(&action.sa_mask, SIGUSR1);
	sigaction(SIGCONT, &action, 0);
	signal(SIGINT, SIG_IGN);
}

uintptr_t
thread_id(void)
{
	return (uintptr_t)pthread_self();
}

void
block_ms(int ms)
{
	struct timespec duration = {ms / 1000, (ms % 1000) * 1000000};
	nanosleep(&duration, 0);
}

int
set_thread_state(int value)
{
	thread_value = value;
	errno = value + 100;
	return errno;
}

int
get_thread_value(void)
{
	return thread_value;
}

int
get_errno_value(void)
{
	return errno;
}

uint32_t
atomic_add(uint32_t *value, uint32_t delta)
{
	return __atomic_add_fetch(value, delta, __ATOMIC_SEQ_CST);
}

int
block_read(int *value, int ms)
{
	block_ms(ms);
	return *value;
}

int
call_callback(int value)
{
	return goCallback(value) + 1;
}

static void *
foreign_thread(void *arg)
{
	return (void *)(intptr_t)goCallback((int)(intptr_t)arg);
}

int
call_foreign_thread(int value)
{
	pthread_t thread;
	void *result;
	if (pthread_create(&thread, 0, foreign_thread, (void *)(intptr_t)value) != 0)
		return -1;
	if (pthread_join(thread, &result) != 0)
		return -2;
	return (int)(intptr_t)result;
}

void
raise_cont(void)
{
	raise(SIGCONT);
}

void
raise_int(void)
{
	raise(SIGINT);
}

int
inherited_cont_count(void)
{
	return cont_count;
}

int
cont_handler_is_inherited(void)
{
	struct sigaction action;
	return sigaction(SIGCONT, 0, &action) == 0 && action.sa_handler == inherited_cont_handler &&
	       (action.sa_flags & SA_RESTART) != 0 && sigismember(&action.sa_mask, SIGUSR1) == 1;
}

int
cont_is_ignored(void)
{
	struct sigaction action;
	return sigaction(SIGCONT, 0, &action) == 0 && action.sa_handler == SIG_IGN;
}

int
int_is_ignored(void)
{
	struct sigaction action;
	return sigaction(SIGINT, 0, &action) == 0 && action.sa_handler == SIG_IGN;
}

void
pump_signals(void)
{
	for (int i = 0; i < 100; i++)
		sched_yield();
}

void
touch(void *p)
{
	(void)p;
}
