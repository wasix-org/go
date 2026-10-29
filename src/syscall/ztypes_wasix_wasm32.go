// Code generated from wasix-libc v2026-07-30.1 headers; DO NOT EDIT.

//go:build wasix && wasm32

package syscall

import "unsafe"

const (
	sizeofPtr      = 4
	sizeofShort    = 2
	sizeofInt      = 4
	sizeofLong     = 4
	sizeofLongLong = 8
	PathMax        = 4096
)

type (
	_C_short     int16
	_C_int       int32
	_C_long      int32
	_C_long_long int64
	_Socklen     uint32
	_Gid_t       uint32
)

type Timespec struct {
	Sec  int64
	Nsec int32
	_    int32
}

type Timeval struct {
	Sec  int64
	Usec int64
}

func setTimespec(sec, nsec int64) Timespec { return Timespec{Sec: sec, Nsec: int32(nsec)} }
func setTimeval(sec, usec int64) Timeval   { return Timeval{Sec: sec, Usec: usec} }

type Rusage struct {
	Utime       Timeval
	Stime       Timeval
	Maxrss      int32
	Ixrss       int32
	Idrss       int32
	Isrss       int32
	Minflt      int32
	Majflt      int32
	Nswap       int32
	Inblock     int32
	Oublock     int32
	Msgsnd      int32
	Msgrcv      int32
	Nsignals    int32
	Nvcsw       int32
	Nivcsw      int32
	X__reserved [16]int32
}

type Rlimit struct {
	Cur uint64
	Max uint64
}

type Stat_t struct {
	Dev         uint64
	Ino         uint64
	Nlink       uint64
	Mode        uint32
	Uid         uint32
	Gid         uint32
	_           uint32
	Rdev        uint64
	Size        int64
	Blksize     int32
	_           int32
	Blocks      int64
	Atim        Timespec
	Mtim        Timespec
	Ctim        Timespec
	X__reserved [3]int64
}

// Dirent is the stable record format produced by ReadDirent. wasix-libc's
// struct dirent is variable-sized and has no record-length field, so it cannot
// be exposed directly through the historical syscall.ReadDirent API.
type Dirent struct {
	Ino    uint64
	Off    int64
	Reclen uint16
	Type   uint8
	Name   [256]int8
	_      [5]byte
}

type Flock_t struct {
	Type   int16
	Whence int16
	_      [4]byte
	Start  int64
	Len    int64
	Pid    int32
	_      [4]byte
}

type RawSockaddr struct {
	Family uint16
	Data   [14]int8
}

type RawSockaddrAny struct {
	Addr RawSockaddr
	Pad  [32]int8
}

type RawSockaddrInet4 struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]uint8
}

type RawSockaddrInet6 struct {
	Family   uint16
	Port     uint16
	Flowinfo uint32
	Addr     [16]byte
	Scope_id uint32
	_        [4]byte
}

type RawSockaddrUnix struct {
	Family uint16
	Path   [108]int8
	_      [2]byte
}

type Iovec struct {
	Base *byte
	Len  uint32
}

func (iov *Iovec) SetLen(length int) { iov.Len = uint32(length) }

type Msghdr struct {
	Name       *byte
	Namelen    uint32
	Iov        *Iovec
	Iovlen     int32
	Control    *byte
	Controllen uint32
	Flags      int32
}

func (msghdr *Msghdr) SetControllen(length int) { msghdr.Controllen = uint32(length) }

// Cmsghdr describes the conventional POSIX control-message framing used by
// package syscall's parsing helpers. The normal WASIX headers do not expose
// cmsghdr and libc does not support ancillary data; sendmsg and recvmsg reject
// non-empty control buffers.
type Cmsghdr struct {
	Len   uint32
	Level int32
	Type  int32
}

func (cmsg *Cmsghdr) SetLen(length int) { cmsg.Len = uint32(length) }

type Linger struct {
	Onoff  int32
	Linger int32
}

type IPMreq struct {
	Multiaddr [4]byte
	Interface [4]byte
}

type IPMreqn struct {
	Multiaddr [4]byte
	Address   [4]byte
	Ifindex   int32
}

type IPv6Mreq struct {
	Multiaddr [16]byte
	Interface uint32
}

type Inet4Pktinfo struct {
	Ifindex  int32
	Spec_dst [4]byte
	Addr     [4]byte
}

type Inet6Pktinfo struct {
	Addr    [16]byte
	Ifindex uint32
}

type IPv6MTUInfo struct {
	Addr RawSockaddrInet6
	Mtu  uint32
	_    [4]byte
}

type ICMPv6Filter struct{ Data [8]uint32 }
type Ucred struct {
	Pid int32
	Uid uint32
	Gid uint32
}

type Sigset_t struct{ Bits [2]uint32 }

type Sigaction_t struct {
	Handler  uintptr
	Mask     Sigset_t
	Flags    int32
	Restorer uintptr
}

type WaitStatus uint32

const (
	SizeofSockaddrAny   = 48
	SizeofSockaddrInet4 = 16
	SizeofSockaddrInet6 = 32
	SizeofSockaddrUnix  = 112
	SizeofLinger        = 8
	SizeofIPMreq        = 8
	SizeofIPMreqn       = 12
	SizeofIPv6Mreq      = 20
	SizeofInet4Pktinfo  = 12
	SizeofInet6Pktinfo  = 20
	SizeofIPv6MTUInfo   = 40
	SizeofICMPv6Filter  = 32
	SizeofUcred         = 12
	SizeofCmsghdr       = 12
)

var _ [144 - unsafe.Sizeof(Stat_t{})]byte
var _ [unsafe.Sizeof(Stat_t{}) - 144]byte
var _ [24 - unsafe.Offsetof(Stat_t{}.Mode)]byte
var _ [unsafe.Offsetof(Stat_t{}.Mode) - 24]byte
var _ [48 - unsafe.Offsetof(Stat_t{}.Size)]byte
var _ [unsafe.Offsetof(Stat_t{}.Size) - 48]byte
var _ [72 - unsafe.Offsetof(Stat_t{}.Atim)]byte
var _ [unsafe.Offsetof(Stat_t{}.Atim) - 72]byte
var _ [152 - unsafe.Sizeof(Rusage{})]byte
var _ [unsafe.Sizeof(Rusage{}) - 152]byte
var _ [88 - unsafe.Offsetof(Rusage{}.X__reserved)]byte
var _ [unsafe.Offsetof(Rusage{}.X__reserved) - 88]byte
var _ [16 - unsafe.Sizeof(Timespec{})]byte
var _ [unsafe.Sizeof(Timespec{}) - 16]byte
var _ [16 - unsafe.Sizeof(Timeval{})]byte
var _ [unsafe.Sizeof(Timeval{}) - 16]byte
var _ [8 - unsafe.Sizeof(Iovec{})]byte
var _ [unsafe.Sizeof(Iovec{}) - 8]byte
var _ [28 - unsafe.Sizeof(Msghdr{})]byte
var _ [unsafe.Sizeof(Msghdr{}) - 28]byte
var _ [20 - unsafe.Sizeof(Sigaction_t{})]byte
var _ [unsafe.Sizeof(Sigaction_t{}) - 20]byte
var _ [48 - unsafe.Sizeof(RawSockaddrAny{})]byte
var _ [unsafe.Sizeof(RawSockaddrAny{}) - 48]byte
