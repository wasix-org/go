#!/usr/bin/env bash

# Copyright 2026 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

set -eu

readonly libc_source=${WASIX_LIBC_SOURCE:?set WASIX_LIBC_SOURCE to the wasix-libc source}
readonly libc_sysroot=${WASIX_LIBC_SYSROOT:?set WASIX_LIBC_SYSROOT to the matching built sysroot}
readonly libc_version=${WASIX_LIBC_VERSION:?set WASIX_LIBC_VERSION to the pinned wasix-libc version}
readonly cc=${CC:-clang}
readonly resource_dir=${CLANG_RESOURCE_DIR:-$($cc -print-resource-dir)}
readonly source_dir=$(cd -- "$(dirname -- "$0")" && pwd)
readonly symbols=$libc_source/expected/wasm32-wasi/defined-symbols.txt
readonly api_wasix_header=$libc_source/libc-bottom-half/headers/public/wasi/api_wasix.h
readonly libc_header=$libc_source/libc-bottom-half/headers/public/wasi/libc.h
readonly chdir_source=$libc_source/libc-bottom-half/sources/chdir.c
readonly dup2_source=$libc_source/libc-bottom-half/cloudlibc/src/libc/unistd/dup2.c
readonly dup3_source=$libc_source/libc-bottom-half/cloudlibc/src/libc/unistd/dup3.c
readonly fcntl_source=$libc_source/libc-bottom-half/cloudlibc/src/libc/fcntl/fcntl.c
readonly openat_source=$libc_source/libc-bottom-half/cloudlibc/src/libc/fcntl/openat.c
readonly preopens_source=$libc_source/libc-bottom-half/sources/preopens.c
readonly wait4_source=$libc_source/libc-top-half/musl/src/linux/wait4.c

test -f "$libc_sysroot/include/__header_fcntl.h"
test -f "$symbols"
test -f "$api_wasix_header"
test -f "$libc_header"
test -f "$chdir_source"
test -f "$dup2_source"
test -f "$dup3_source"
test -f "$fcntl_source"
test -f "$openat_source"
test -f "$preopens_source"
test -f "$wait4_source"

while read -r symbol; do
	if [[ "$symbol" == __go_wasix_* ]]; then
		continue
	fi
	if ! grep -Fqx "$symbol" "$symbols"; then
		echo "libc import is not exported by wasix-libc $libc_version: $symbol" >&2
		exit 1
	fi
done < <(sed -n 's|//go:wasmimport libc ||p' "$source_dir/libc_wasix_wasm32.go")

for symbol in __wasilibc_populate_preopens_init __wasilibc_register_preopened_fd; do
	if ! grep -Fqx "$symbol" "$symbols"; then
		echo "namespace bridge dependency is not exported by wasix-libc $libc_version: $symbol" >&2
		exit 1
	fi
done

grep -Fqx 'int __wasilibc_register_preopened_fd(int fd, const char *prefix);' "$libc_header"
grep -Fqx '#define __WASI_SOCK_OPTION_LAST_ERROR (UINT8_C(11))' "$api_wasix_header"
grep -Fqx 'int chdir_legacy(const char *path)' "$chdir_source"
grep -Fqx 'volatile int __wasilibc_populate_preopens_init __attribute__((__weak__)) = (int)0;' "$preopens_source"
grep -Fqx '__attribute__((constructor(51)))' "$preopens_source"
grep -Fqx '    __wasi_errno_t error = __wasi_fd_renumber(fd, newfd);' "$dup2_source"
grep -Fqx '    __wasi_errno_t error = __wasi_fd_renumber(fd, newfd);' "$dup3_source"
grep -Fqx '    case F_DUPFD_CLOEXEC: {' "$fcntl_source"
grep -Fqx '      __wasi_bool_t cloexec = cmd == F_DUPFD_CLOEXEC;' "$fcntl_source"
grep -Fqx '      __wasi_errno_t error = __wasi_fd_dup2(fildes, min_res_fd, cloexec, &fd);' "$fcntl_source"
grep -Fqx '  __wasi_errno_t error = __wasi_fd_fdstat_get(fd, &fsb_cur);' "$openat_source"
grep -Fqx '  __wasi_rights_t fs_rights_base = max & fsb_cur.fs_rights_inheriting;' "$openat_source"
grep -Fqx '  __wasi_rights_t fs_rights_inheriting = fsb_cur.fs_rights_inheriting;' "$openat_source"
grep -Fqx $'\tr = waitpid(pid, status, options);' "$wait4_source"
grep -Fqx $'\treturn __syscall_ret(r);' "$wait4_source"

"$cc" --target=wasm32-wasi --sysroot="$libc_sysroot" -isystem "$resource_dir/include" \
	-D_GNU_SOURCE -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS \
	-x c -fsyntax-only - <<'EOF'
#include <stddef.h>
#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <netinet/in.h>
#include <signal.h>
#include <spawn.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <sys/un.h>
#include <time.h>

#define ASSERT_SIZE(type, size) _Static_assert(sizeof(type) == size, #type " size")
#define ASSERT_OFFSET(type, field, offset) _Static_assert(offsetof(type, field) == offset, #type "." #field " offset")

ASSERT_SIZE(struct timespec, 16);
ASSERT_SIZE(struct timeval, 16);
ASSERT_SIZE(struct stat, 144);
ASSERT_OFFSET(struct stat, st_mode, 24);
ASSERT_OFFSET(struct stat, st_size, 48);
ASSERT_OFFSET(struct stat, st_atim, 72);
ASSERT_SIZE(struct rusage, 152);
ASSERT_SIZE(struct iovec, 8);
ASSERT_SIZE(struct msghdr, 28);
ASSERT_SIZE(struct sockaddr_in, 16);
ASSERT_SIZE(struct sockaddr_in6, 32);
ASSERT_SIZE(struct sockaddr_un, 112);
ASSERT_SIZE(struct sockaddr_storage, 48);
ASSERT_SIZE(struct sigaction, 20);
ASSERT_SIZE(sigset_t, 8);
ASSERT_SIZE(posix_spawn_file_actions_t, 76);
ASSERT_SIZE(posix_spawnattr_t, 96);

_Static_assert(EINVAL == 28, "EINVAL");
_Static_assert(ENOSYS == 52, "ENOSYS");
_Static_assert(ENOTBLK == 200 && EHWPOISON == 254, "compatibility errno range");
_Static_assert(O_RDONLY == 0x04000000, "O_RDONLY");
_Static_assert(O_CLOEXEC == 0x40000000, "O_CLOEXEC");
_Static_assert(S_IFIFO == 0xc000 && S_IFSOCK == 0xe000, "file types");
_Static_assert(AF_INET == 1 && AF_INET6 == 2 && AF_UNIX == 3, "address families");
_Static_assert(SOCK_CLOEXEC == 0x2000 && SOCK_NONBLOCK == 0x4000, "socket flags");
_Static_assert(SOL_SOCKET == 0x7fffffff, "SOL_SOCKET");
_Static_assert(SHUT_RD == 1 && SHUT_WR == 2 && SHUT_RDWR == 3, "shutdown flags");
_Static_assert(RUSAGE_SELF == 1 && RUSAGE_CHILDREN == 2, "rusage selectors");
_Static_assert(RLIMIT_LOCKS == 10 && RLIMIT_NLIMITS == 16, "rlimit selectors");
_Static_assert(AT_FDCWD == -2 && AT_SYMLINK_NOFOLLOW == 1, "at constants");
_Static_assert(UTIME_NOW == -1 && UTIME_OMIT == -2, "utime constants");
EOF
