// Code generated from wasix-libc v2026-07-30.1 headers; DO NOT EDIT.

//go:build wasix && wasm32

package syscall

import "runtime"

const (
	E2BIG           Errno = 1
	EACCES          Errno = 2
	EADDRINUSE      Errno = 3
	EADDRNOTAVAIL   Errno = 4
	EAFNOSUPPORT    Errno = 5
	EAGAIN          Errno = 6
	EALREADY        Errno = 7
	EBADF           Errno = 8
	EBADMSG         Errno = 9
	EBUSY           Errno = 10
	ECANCELED       Errno = 11
	ECHILD          Errno = 12
	ECONNABORTED    Errno = 13
	ECONNREFUSED    Errno = 14
	ECONNRESET      Errno = 15
	EDEADLK         Errno = 16
	EDESTADDRREQ    Errno = 17
	EDOM            Errno = 18
	EDQUOT          Errno = 19
	EEXIST          Errno = 20
	EFAULT          Errno = 21
	EFBIG           Errno = 22
	EHOSTUNREACH    Errno = 23
	EIDRM           Errno = 24
	EILSEQ          Errno = 25
	EINPROGRESS     Errno = 26
	EINTR           Errno = 27
	EINVAL          Errno = 28
	EIO             Errno = 29
	EISCONN         Errno = 30
	EISDIR          Errno = 31
	ELOOP           Errno = 32
	EMFILE          Errno = 33
	EMLINK          Errno = 34
	EMSGSIZE        Errno = 35
	EMULTIHOP       Errno = 36
	ENAMETOOLONG    Errno = 37
	ENETDOWN        Errno = 38
	ENETRESET       Errno = 39
	ENETUNREACH     Errno = 40
	ENFILE          Errno = 41
	ENOBUFS         Errno = 42
	ENODEV          Errno = 43
	ENOENT          Errno = 44
	ENOEXEC         Errno = 45
	ENOLCK          Errno = 46
	ENOLINK         Errno = 47
	ENOMEM          Errno = 48
	ENOMSG          Errno = 49
	ENOPROTOOPT     Errno = 50
	ENOSPC          Errno = 51
	ENOSYS          Errno = 52
	ENOTCONN        Errno = 53
	ENOTDIR         Errno = 54
	ENOTEMPTY       Errno = 55
	ENOTRECOVERABLE Errno = 56
	ENOTSOCK        Errno = 57
	ENOTSUP         Errno = 58
	ENOTTY          Errno = 59
	ENXIO           Errno = 60
	EOVERFLOW       Errno = 61
	EOWNERDEAD      Errno = 62
	EPERM           Errno = 63
	EPIPE           Errno = 64
	EPROTO          Errno = 65
	EPROTONOSUPPORT Errno = 66
	EPROTOTYPE      Errno = 67
	ERANGE          Errno = 68
	EROFS           Errno = 69
	ESPIPE          Errno = 70
	ESRCH           Errno = 71
	ESTALE          Errno = 72
	ETIMEDOUT       Errno = 73
	ETXTBSY         Errno = 74
	EXDEV           Errno = 75
	ENOTCAPABLE     Errno = 76
	ESHUTDOWN       Errno = 77
	EMEMVIOLATION   Errno = 78
	EUNKNOWN        Errno = 79
	EPENDING        Errno = 80
	ENOTBLK         Errno = 200
	ECHRNG          Errno = 201
	EL2NSYNC        Errno = 202
	EL3HLT          Errno = 203
	EL3RST          Errno = 204
	ELNRNG          Errno = 205
	EUNATCH         Errno = 206
	ENOCSI          Errno = 207
	EL2HLT          Errno = 208
	EBADE           Errno = 209
	EBADR           Errno = 210
	EXFULL          Errno = 211
	ENOANO          Errno = 212
	EBADRQC         Errno = 213
	EBADSLT         Errno = 214
	EBFONT          Errno = 215
	ENOSTR          Errno = 216
	ENODATA         Errno = 217
	ETIME           Errno = 218
	ENOSR           Errno = 219
	ENONET          Errno = 220
	ENOPKG          Errno = 221
	EREMOTE         Errno = 222
	EADV            Errno = 223
	ESRMNT          Errno = 224
	ECOMM           Errno = 225
	EDOTDOT         Errno = 226
	ENOTUNIQ        Errno = 227
	EBADFD          Errno = 228
	EREMCHG         Errno = 229
	ELIBACC         Errno = 230
	ELIBBAD         Errno = 231
	ELIBSCN         Errno = 232
	ELIBMAX         Errno = 233
	ELIBEXEC        Errno = 234
	ERESTART        Errno = 235
	ESTRPIPE        Errno = 236
	EUSERS          Errno = 237
	ESOCKTNOSUPPORT Errno = 238
	EPFNOSUPPORT    Errno = 239
	ETOOMANYREFS    Errno = 240
	EHOSTDOWN       Errno = 241
	EUCLEAN         Errno = 242
	ENOTNAM         Errno = 243
	ENAVAIL         Errno = 244
	EISNAM          Errno = 245
	EREMOTEIO       Errno = 246
	ENOMEDIUM       Errno = 247
	EMEDIUMTYPE     Errno = 248
	ENOKEY          Errno = 249
	EKEYEXPIRED     Errno = 250
	EKEYREVOKED     Errno = 251
	EKEYREJECTED    Errno = 252
	ERFKILL         Errno = 253
	EHWPOISON       Errno = 254

	EOPNOTSUPP  = ENOTSUP
	EWOULDBLOCK = EAGAIN
)

var errors = [...]string{
	E2BIG: "argument list too long", EACCES: "permission denied",
	EADDRINUSE: "address already in use", EADDRNOTAVAIL: "address not available",
	EAFNOSUPPORT: "address family not supported", EAGAIN: "resource temporarily unavailable",
	EALREADY: "operation already in progress", EBADF: "bad file descriptor",
	EBADMSG: "bad message", EBUSY: "device or resource busy",
	ECANCELED: "operation canceled", ECHILD: "no child processes",
	ECONNABORTED: "connection aborted", ECONNREFUSED: "connection refused",
	ECONNRESET: "connection reset by peer", EDEADLK: "resource deadlock avoided",
	EDESTADDRREQ: "destination address required", EDOM: "numerical argument out of domain",
	EDQUOT: "disk quota exceeded", EEXIST: "file exists", EFAULT: "bad address",
	EFBIG: "file too large", EHOSTUNREACH: "host is unreachable",
	EIDRM: "identifier removed", EILSEQ: "illegal byte sequence",
	EINPROGRESS: "operation now in progress", EINTR: "interrupted system call",
	EINVAL: "invalid argument", EIO: "input/output error", EISCONN: "socket is connected",
	EISDIR: "is a directory", ELOOP: "too many symbolic links",
	EMFILE: "too many open files", EMLINK: "too many links", EMSGSIZE: "message too long",
	EMULTIHOP: "multihop attempted", ENAMETOOLONG: "file name too long",
	ENETDOWN: "network is down", ENETRESET: "network dropped connection on reset",
	ENETUNREACH: "network is unreachable", ENFILE: "file table overflow",
	ENOBUFS: "no buffer space available", ENODEV: "no such device",
	ENOENT: "no such file or directory", ENOEXEC: "exec format error",
	ENOLCK: "no locks available", ENOLINK: "link has been severed", ENOMEM: "out of memory",
	ENOMSG: "no message of desired type", ENOPROTOOPT: "protocol not available",
	ENOSPC: "no space left on device", ENOSYS: "not implemented on " + runtime.GOOS,
	ENOTCONN: "socket is not connected", ENOTDIR: "not a directory",
	ENOTEMPTY: "directory not empty", ENOTRECOVERABLE: "state not recoverable",
	ENOTSOCK: "socket operation on non-socket", ENOTSUP: "operation not supported",
	ENOTTY: "inappropriate ioctl for device", ENXIO: "no such device or address",
	EOVERFLOW: "value too large", EOWNERDEAD: "owner died", EPERM: "operation not permitted",
	EPIPE: "broken pipe", EPROTO: "protocol error", EPROTONOSUPPORT: "protocol not supported",
	EPROTOTYPE: "protocol wrong type for socket", ERANGE: "result out of range",
	EROFS: "read-only file system", ESPIPE: "illegal seek", ESRCH: "no such process",
	ESTALE: "stale file handle", ETIMEDOUT: "connection timed out", ETXTBSY: "text file busy",
	EXDEV: "cross-device link", ENOTCAPABLE: "capabilities insufficient",
	ESHUTDOWN: "cannot send after socket shutdown", EMEMVIOLATION: "memory access violation",
	EUNKNOWN: "unknown error", EPENDING: "operation pending",
	ENOTBLK: "block device required", ECHRNG: "channel number out of range",
	EL2NSYNC: "level 2 not synchronized", EL3HLT: "level 3 halted",
	EL3RST: "level 3 reset", ELNRNG: "link number out of range",
	EUNATCH: "protocol driver not attached", ENOCSI: "no CSI structure available",
	EL2HLT: "level 2 halted", EBADE: "invalid exchange", EBADR: "invalid request descriptor",
	EXFULL: "exchange full", ENOANO: "no anode", EBADRQC: "invalid request code",
	EBADSLT: "invalid slot", EBFONT: "bad font file format",
	ENOSTR: "device not a stream", ENODATA: "no data available", ETIME: "timer expired",
	ENOSR: "out of streams resources", ENONET: "machine is not on the network",
	ENOPKG: "package not installed", EREMOTE: "object is remote", EADV: "advertise error",
	ESRMNT: "srmount error", ECOMM: "communication error on send",
	EDOTDOT: "RFS specific error", ENOTUNIQ: "name not unique on network",
	EBADFD: "file descriptor in bad state", EREMCHG: "remote address changed",
	ELIBACC: "cannot access a needed shared library", ELIBBAD: "accessing a corrupted shared library",
	ELIBSCN: "lib section in a.out corrupted", ELIBMAX: "attempting to link in too many shared libraries",
	ELIBEXEC: "cannot exec a shared library directly", ERESTART: "interrupted system call should be restarted",
	ESTRPIPE: "streams pipe error", EUSERS: "too many users",
	ESOCKTNOSUPPORT: "socket type not supported", EPFNOSUPPORT: "protocol family not supported",
	ETOOMANYREFS: "too many references", EHOSTDOWN: "host is down",
	EUCLEAN: "structure needs cleaning", ENOTNAM: "not a XENIX named type file",
	ENAVAIL: "no XENIX semaphores available", EISNAM: "is a named type file",
	EREMOTEIO: "remote I/O error", ENOMEDIUM: "no medium found",
	EMEDIUMTYPE: "wrong medium type", ENOKEY: "required key not available",
	EKEYEXPIRED: "key has expired", EKEYREVOKED: "key has been revoked",
	EKEYREJECTED: "key was rejected by service", ERFKILL: "operation not possible due to RF-kill",
	EHWPOISON: "memory page has hardware error",
}

const (
	SIGHUP Signal = 1 + iota
	SIGINT
	SIGQUIT
	SIGILL
	SIGTRAP
	SIGABRT
	SIGBUS
	SIGFPE
	SIGKILL
	SIGUSR1
	SIGSEGV
	SIGUSR2
	SIGPIPE
	SIGALRM
	SIGTERM
	SIGSTKFLT
	SIGCHLD
	SIGCONT
	SIGSTOP
	SIGTSTP
	SIGTTIN
	SIGTTOU
	SIGURG
	SIGXCPU
	SIGXFSZ
	SIGVTALRM
	SIGPROF
	SIGWINCH
	SIGIO
	SIGPWR
	SIGSYS
)

const (
	SIGIOT    = SIGABRT
	SIGPOLL   = SIGIO
	SIGUNUSED = SIGSYS
)

var signals = [...]string{
	SIGHUP: "hangup", SIGINT: "interrupt", SIGQUIT: "quit", SIGILL: "illegal instruction",
	SIGTRAP: "trace/breakpoint trap", SIGABRT: "aborted", SIGBUS: "bus error",
	SIGFPE: "floating point exception", SIGKILL: "killed", SIGUSR1: "user defined signal 1",
	SIGSEGV: "segmentation fault", SIGUSR2: "user defined signal 2", SIGPIPE: "broken pipe",
	SIGALRM: "alarm clock", SIGTERM: "terminated", SIGSTKFLT: "stack fault",
	SIGCHLD: "child exited", SIGCONT: "continued", SIGSTOP: "stopped (signal)",
	SIGTSTP: "stopped", SIGTTIN: "stopped (tty input)", SIGTTOU: "stopped (tty output)",
	SIGURG: "urgent I/O condition", SIGXCPU: "CPU time limit exceeded",
	SIGXFSZ: "file size limit exceeded", SIGVTALRM: "virtual timer expired",
	SIGPROF: "profiling timer expired", SIGWINCH: "window changed", SIGIO: "I/O possible",
	SIGPWR: "power failure", SIGSYS: "bad system call",
}

const (
	O_APPEND    = 0x00000001
	O_DSYNC     = 0x00000002
	O_NONBLOCK  = 0x00000004
	O_RSYNC     = 0x00000008
	O_SYNC      = 0x00000010
	O_CREAT     = 0x00001000
	O_DIRECTORY = 0x00002000
	O_EXCL      = 0x00004000
	O_TRUNC     = 0x00008000
	O_NOFOLLOW  = 0x01000000
	O_EXEC      = 0x02000000
	O_RDONLY    = 0x04000000
	O_SEARCH    = 0x08000000
	O_WRONLY    = 0x10000000
	O_RDWR      = O_RDONLY | O_WRONLY
	O_ACCMODE   = O_EXEC | O_RDWR | O_SEARCH
	O_CLOEXEC   = 0x40000000
	O_CREATE    = O_CREAT
	O_NOCTTY    = 0
)

const (
	F_GETFD = 1 + iota
	F_SETFD
	F_GETFL
	F_SETFL
	F_DUPFD
	F_DUPFD_CLOEXEC
)

const (
	F_GETLK  = 7
	F_SETLK  = 8
	F_SETLKW = 9
)

const FD_CLOEXEC = 1

const (
	PRIO_PROCESS = iota
	PRIO_PGRP
	PRIO_USER
)

const (
	TCIFLUSH = iota
	TCOFLUSH
	TCIOFLUSH
)

const (
	F_RDLCK = 0
	F_WRLCK = 1
	F_UNLCK = 2
)

const (
	S_IFBLK  = 0x6000
	S_IFCHR  = 0x2000
	S_IFDIR  = 0x4000
	S_IFLNK  = 0xa000
	S_IFREG  = 0x8000
	S_IFSOCK = 0xe000
	S_IFIFO  = 0xc000
	S_IFMT   = S_IFBLK | S_IFCHR | S_IFDIR | S_IFIFO | S_IFLNK | S_IFREG | S_IFSOCK
	S_ISUID  = 0x800
	S_ISGID  = 0x400
	S_ISVTX  = 0x200
	S_IRWXU  = 0x1c0
	S_IRUSR  = 0x100
	S_IWUSR  = 0x080
	S_IXUSR  = 0x040
	S_IRWXG  = 0x038
	S_IRGRP  = 0x020
	S_IWGRP  = 0x010
	S_IXGRP  = 0x008
	S_IRWXO  = 0x007
	S_IROTH  = 0x004
	S_IWOTH  = 0x002
	S_IXOTH  = 0x001
	S_IREAD  = S_IRUSR
	S_IWRITE = S_IWUSR
	S_IEXEC  = S_IXUSR
)

const (
	AF_UNSPEC = 0
	AF_INET   = 1
	AF_INET6  = 2
	AF_UNIX   = 3
	AF_LOCAL  = AF_UNIX
	PF_UNSPEC = AF_UNSPEC
	PF_INET   = AF_INET
	PF_INET6  = AF_INET6
	PF_UNIX   = AF_UNIX
	PF_LOCAL  = AF_LOCAL
)

const (
	SOCK_STREAM    = 1
	SOCK_DGRAM     = 2
	SOCK_RAW       = 3
	SOCK_SEQPACKET = 4
	SOCK_CLOEXEC   = 0x2000
	SOCK_NONBLOCK  = 0x4000
)

const (
	SOL_IP     = 0
	SOL_TCP    = 6
	SOL_UDP    = 17
	SOL_IPV6   = 41
	SOL_SOCKET = 0x7fffffff
)

const (
	SO_REUSEPORT    = 1
	SO_REUSEADDR    = 2
	SO_NODELAY      = 3
	SO_DONTROUTE    = 4
	SO_ONLYV6       = 5
	SO_BROADCAST    = 6
	SO_ACCEPTCONN   = 10
	SO_ERROR        = 11
	SO_KEEPALIVE    = 12
	SO_LINGER       = 13
	SO_OOBINLINE    = 14
	SO_RCVBUF       = 15
	SO_SNDBUF       = 16
	SO_RCVLOWAT     = 17
	SO_SNDLOWAT     = 18
	SO_RCVTIMEO     = 19
	SO_SNDTIMEO     = 20
	SO_TYPE         = 25
	SO_PROTOCOL     = 26
	SO_BINDTODEVICE = 0
)

const (
	IPPROTO_IP          = 0
	IPPROTO_TCP         = 6
	IPPROTO_UDP         = 17
	IPPROTO_IPV6        = 41
	IPPROTO_RAW         = 255
	TCP_NODELAY         = 1
	TCP_KEEPIDLE        = 4
	TCP_KEEPINTVL       = 5
	TCP_KEEPCNT         = 6
	IP_TTL              = 2
	IP_MULTICAST_IF     = 32
	IP_MULTICAST_LOOP   = 34
	IP_ADD_MEMBERSHIP   = 35
	IP_DROP_MEMBERSHIP  = 36
	IPV6_UNICAST_HOPS   = 16
	IPV6_MULTICAST_IF   = 17
	IPV6_MULTICAST_HOPS = 18
	IPV6_MULTICAST_LOOP = 19
	IPV6_JOIN_GROUP     = 20
	IPV6_LEAVE_GROUP    = 21
	IPV6_V6ONLY         = 26
)

const (
	MSG_OOB          = 0x1
	MSG_PEEK         = 0x2
	MSG_DONTROUTE    = 0x4
	MSG_CTRUNC       = 0x8
	MSG_TRUNC        = 0x20
	MSG_DONTWAIT     = 0x40
	MSG_EOR          = 0x80
	MSG_WAITALL      = 0x100
	MSG_NOSIGNAL     = 0x4000
	MSG_CMSG_CLOEXEC = 0x40000000
	SCM_RIGHTS       = 1
	SCM_CREDENTIALS  = 2
	SOMAXCONN        = 128
	SHUT_RD          = 1
	SHUT_WR          = 2
	SHUT_RDWR        = 3
)

const (
	DT_UNKNOWN = 0
	DT_BLK     = 1
	DT_CHR     = 2
	DT_DIR     = 3
	DT_REG     = 4
	DT_LNK     = 7
	DT_SOCK    = 255
	DT_FIFO    = 6
)

const (
	AT_FDCWD            = -2
	AT_EACCESS          = 0
	AT_SYMLINK_NOFOLLOW = 1
	AT_SYMLINK_FOLLOW   = 2
	AT_REMOVEDIR        = 4
	UTIME_NOW           = -1
	UTIME_OMIT          = -2
)

const (
	PROT_NONE           = 0
	PROT_READ           = 1
	PROT_WRITE          = 2
	PROT_EXEC           = 4
	MAP_SHARED          = 1
	MAP_PRIVATE         = 2
	MAP_FILE            = 0
	MAP_FIXED           = 0x10
	MAP_ANON            = 0x20
	MAP_ANONYMOUS       = MAP_ANON
	MAP_GROWSDOWN       = 0x100
	MAP_DENYWRITE       = 0x800
	MAP_EXECUTABLE      = 0x1000
	MAP_LOCKED          = 0x2000
	MAP_NORESERVE       = 0x4000
	MAP_POPULATE        = 0x8000
	MAP_NONBLOCK        = 0x10000
	MAP_STACK           = 0x20000
	MAP_HUGETLB         = 0x40000
	MAP_SYNC            = 0x80000
	MAP_FIXED_NOREPLACE = 0x100000
	MS_ASYNC            = 1
	MS_INVALIDATE       = 2
	MS_SYNC             = 4
)

const (
	RLIMIT_CPU = iota
	RLIMIT_FSIZE
	RLIMIT_DATA
	RLIMIT_STACK
	RLIMIT_CORE
	RLIMIT_RSS
	RLIMIT_NPROC
	RLIMIT_NOFILE
	RLIMIT_MEMLOCK
	RLIMIT_AS
	RLIMIT_LOCKS
	RLIMIT_SIGPENDING
	RLIMIT_MSGQUEUE
	RLIMIT_NICE
	RLIMIT_RTPRIO
	RLIMIT_RTTIME
	RLIMIT_NLIMITS
)

const (
	RUSAGE_SELF     = 1
	RUSAGE_CHILDREN = 2
	RLIM_INFINITY   = ^uint64(0)
	RLIM_SAVED_CUR  = RLIM_INFINITY
	RLIM_SAVED_MAX  = RLIM_INFINITY
	RLIM_NLIMITS    = RLIMIT_NLIMITS
	WNOHANG         = 1
	WUNTRACED       = 2
	WSTOPPED        = 2
	WEXITED         = 4
	WCONTINUED      = 8
	WNOWAIT         = 0x1000000
	SIG_BLOCK       = 0
	SIG_UNBLOCK     = 1
	SIG_SETMASK     = 2
)
