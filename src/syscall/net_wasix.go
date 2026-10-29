// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix && wasm32

package syscall

import "unsafe"

func (sa *SockaddrInet4) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 1<<16-1 {
		return nil, 0, EINVAL
	}
	sa.raw = RawSockaddrInet4{Family: AF_INET, Addr: sa.Addr}
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0], p[1] = byte(sa.Port>>8), byte(sa.Port)
	return unsafe.Pointer(&sa.raw), SizeofSockaddrInet4, nil
}

func (sa *SockaddrInet6) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 1<<16-1 {
		return nil, 0, EINVAL
	}
	sa.raw = RawSockaddrInet6{Family: AF_INET6, Addr: sa.Addr, Scope_id: sa.ZoneId}
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0], p[1] = byte(sa.Port>>8), byte(sa.Port)
	return unsafe.Pointer(&sa.raw), SizeofSockaddrInet6, nil
}

func (sa *SockaddrUnix) sockaddr() (unsafe.Pointer, _Socklen, error) {
	// WASIX supports anonymous local socket pairs, but not pathname or abstract
	// Unix socket addresses.
	return nil, 0, ENOTSUP
}

func anyToSockaddr(rsa *RawSockaddrAny) (Sockaddr, error) {
	switch rsa.Addr.Family {
	case AF_INET:
		raw := (*RawSockaddrInet4)(unsafe.Pointer(rsa))
		port := (*[2]byte)(unsafe.Pointer(&raw.Port))
		return &SockaddrInet4{Port: int(port[0])<<8 | int(port[1]), Addr: raw.Addr}, nil
	case AF_INET6:
		raw := (*RawSockaddrInet6)(unsafe.Pointer(rsa))
		port := (*[2]byte)(unsafe.Pointer(&raw.Port))
		return &SockaddrInet6{Port: int(port[0])<<8 | int(port[1]), ZoneId: raw.Scope_id, Addr: raw.Addr}, nil
	case AF_UNIX:
		raw := (*RawSockaddrUnix)(unsafe.Pointer(rsa))
		if raw.Path[0] == 0 {
			raw.Path[0] = '@'
		}
		n := 0
		for n < len(raw.Path) && raw.Path[n] != 0 {
			n++
		}
		return &SockaddrUnix{Name: string(unsafe.Slice((*byte)(unsafe.Pointer(&raw.Path[0])), n))}, nil
	default:
		return nil, EAFNOSUPPORT
	}
}

func socket(domain, typ, proto int) (int, error) {
	r := libcSocket(runtime_libcSP(), int32(domain), int32(typ), int32(proto))
	return int(r), errnoIfMinusOne(r)
}

func socketpair(domain, typ, proto int, fd *[2]int32) error {
	return errnoIfMinusOne(libcSocketpair(runtime_libcSP(), int32(domain), int32(typ), int32(proto), fd))
}

func bind(fd int, addr unsafe.Pointer, addrlen _Socklen) error {
	return errnoIfMinusOne(libcBind(runtime_libcSP(), int32(fd), addr, uint32(addrlen)))
}

func connect(fd int, addr unsafe.Pointer, addrlen _Socklen) error {
	return errnoIfMinusOne(libcConnect(runtime_libcSP(), int32(fd), addr, uint32(addrlen)))
}

func Listen(fd, backlog int) error {
	return errnoIfMinusOne(libcListen(runtime_libcSP(), int32(fd), int32(backlog)))
}

func Accept(fd int) (int, Sockaddr, error) { return Accept4(fd, 0) }

func Accept4(fd, flags int) (nfd int, sa Sockaddr, err error) {
	var raw RawSockaddrAny
	n := uint32(SizeofSockaddrAny)
	r := libcAccept4(runtime_libcSP(), int32(fd), unsafe.Pointer(&raw), &n, int32(flags))
	if r == -1 {
		return -1, nil, errnoErr(libcErrno())
	}
	sa, err = anyToSockaddr(&raw)
	if err != nil {
		Close(int(r))
		return -1, nil, err
	}
	return int(r), sa, nil
}

func Getsockname(fd int) (Sockaddr, error) {
	var raw RawSockaddrAny
	n := uint32(SizeofSockaddrAny)
	if r := libcGetsockname(runtime_libcSP(), int32(fd), unsafe.Pointer(&raw), &n); r == -1 {
		return nil, errnoErr(libcErrno())
	}
	return anyToSockaddr(&raw)
}

func getpeername(fd int, raw *RawSockaddrAny, n *_Socklen) error {
	return errnoIfMinusOne(libcGetpeername(runtime_libcSP(), int32(fd), unsafe.Pointer(raw), (*uint32)(n)))
}

func recvfrom(fd int, p []byte, flags int, raw *RawSockaddrAny, n *_Socklen) (int, error) {
	r := libcRecvfrom(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)), int32(flags), unsafe.Pointer(raw), (*uint32)(n))
	return int(r), errnoIfMinusOne(r)
}

func sendto(fd int, p []byte, flags int, addr unsafe.Pointer, addrlen _Socklen) error {
	r := libcSendto(runtime_libcSP(), int32(fd), bytePointer(p), uintptr(len(p)), int32(flags), addr, uint32(addrlen))
	return errnoIfMinusOne(r)
}

func recvmsgRaw(fd int, p, oob []byte, flags int, raw *RawSockaddrAny) (n, oobn, recvflags int, err error) {
	if len(oob) != 0 {
		return 0, 0, 0, ENOTSUP
	}
	msg := Msghdr{Name: (*byte)(unsafe.Pointer(raw)), Namelen: SizeofSockaddrAny}
	var iov Iovec
	if len(p) != 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
		msg.Iov = &iov
		msg.Iovlen = 1
	}
	r := libcRecvmsg(runtime_libcSP(), int32(fd), unsafe.Pointer(&msg), int32(flags))
	if r == -1 {
		return 0, 0, 0, errnoErr(libcErrno())
	}
	return int(r), 0, int(msg.Flags), nil
}

func sendmsgN(fd int, p, oob []byte, addr unsafe.Pointer, addrlen _Socklen, flags int) (int, error) {
	if len(oob) != 0 {
		return 0, ENOTSUP
	}
	msg := Msghdr{Name: (*byte)(addr), Namelen: uint32(addrlen)}
	var iov Iovec
	if len(p) != 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
		msg.Iov = &iov
		msg.Iovlen = 1
	}
	r := libcSendmsg(runtime_libcSP(), int32(fd), unsafe.Pointer(&msg), int32(flags))
	return int(r), errnoIfMinusOne(r)
}

func getsockopt(fd, level, opt int, value unsafe.Pointer, size *_Socklen) error {
	if level == SOL_SOCKET && opt == SO_ERROR {
		if value == nil || size == nil || *size < 4 {
			return EINVAL
		}
		var socketError uint64
		if errno := libcSockGetOptSize(runtime_libcSP(), int32(fd), int32(opt), &socketError); errno != 0 {
			return errnoErr(Errno(errno))
		}
		*(*int32)(value) = int32(socketError)
		*size = 4
		return nil
	}
	return errnoIfMinusOne(libcGetsockopt(runtime_libcSP(), int32(fd), int32(level), int32(opt), value, (*uint32)(size)))
}

func setsockopt(fd, level, opt int, value unsafe.Pointer, size uintptr) error {
	return errnoIfMinusOne(libcSetsockopt(runtime_libcSP(), int32(fd), int32(level), int32(opt), value, uint32(size)))
}

func Shutdown(fd, how int) error {
	return errnoIfMinusOne(libcShutdown(runtime_libcSP(), int32(fd), int32(how)))
}

func StopIO(fd int) error { return Shutdown(fd, SHUT_RDWR) }

func sendfile(outfd, infd int, offset *int64, count int) (int, error) {
	r := libcSendfile(runtime_libcSP(), int32(outfd), int32(infd), offset, uintptr(count))
	return int(r), errnoIfMinusOne(r)
}

func GetsockoptInet4Addr(fd, level, opt int) (value [4]byte, err error) {
	n := _Socklen(len(value))
	err = getsockopt(fd, level, opt, unsafe.Pointer(&value[0]), &n)
	return
}

func GetsockoptIPMreq(fd, level, opt int) (*IPMreq, error) {
	value := new(IPMreq)
	n := _Socklen(SizeofIPMreq)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func GetsockoptIPMreqn(fd, level, opt int) (*IPMreqn, error) {
	value := new(IPMreqn)
	n := _Socklen(SizeofIPMreqn)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func GetsockoptIPv6Mreq(fd, level, opt int) (*IPv6Mreq, error) {
	value := new(IPv6Mreq)
	n := _Socklen(SizeofIPv6Mreq)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func GetsockoptIPv6MTUInfo(fd, level, opt int) (*IPv6MTUInfo, error) {
	value := new(IPv6MTUInfo)
	n := _Socklen(SizeofIPv6MTUInfo)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func GetsockoptICMPv6Filter(fd, level, opt int) (*ICMPv6Filter, error) {
	value := new(ICMPv6Filter)
	n := _Socklen(SizeofICMPv6Filter)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func GetsockoptUcred(fd, level, opt int) (*Ucred, error) {
	value := new(Ucred)
	n := _Socklen(SizeofUcred)
	return value, getsockopt(fd, level, opt, unsafe.Pointer(value), &n)
}

func SetsockoptIPMreqn(fd, level, opt int, value *IPMreqn) error {
	return setsockopt(fd, level, opt, unsafe.Pointer(value), unsafe.Sizeof(*value))
}
