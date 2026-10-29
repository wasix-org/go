#include <stdint.h>

uintptr_t thread_id(void);
void block_ms(int ms);
int set_thread_state(int value);
int get_thread_value(void);
int get_errno_value(void);
uint32_t atomic_add(uint32_t *value, uint32_t delta);
int block_read(int *value, int ms);
int call_callback(int value);
int call_foreign_thread(int value);
void raise_cont(void);
void raise_int(void);
int inherited_cont_count(void);
int cont_handler_is_inherited(void);
int cont_is_ignored(void);
int int_is_ignored(void);
void pump_signals(void);
void touch(void *p);
