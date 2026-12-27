package runner

import (
	"encoding/binary"
	"fmt"
	"syscall"
)

// openLoopback gives this network its own 127.0.0.1. A new network has none,
// so without it a program couldn't talk to itself.
func openLoopback() error {
	s, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		return fmt.Errorf("open netlink: %w", err)
	}
	defer syscall.Close(s)

	const first = 1 // The loopback card is always the first.
	address := []byte{syscall.AF_INET, 8, 0, syscall.RT_SCOPE_HOST, first, 0, 0, 0}
	for _, kind := range []uint16{syscall.IFA_LOCAL, syscall.IFA_ADDRESS} {
		address = binary.NativeEndian.AppendUint16(address, 8)
		address = binary.NativeEndian.AppendUint16(address, kind)
		address = append(address, 127, 0, 0, 1)
	}
	if err := change(s, syscall.RTM_NEWADDR, syscall.NLM_F_CREATE|syscall.NLM_F_REPLACE, address); err != nil {
		return fmt.Errorf("add 127.0.0.1: %w", err)
	}
	up := make([]byte, syscall.SizeofIfInfomsg)
	binary.NativeEndian.PutUint32(up[4:], first)
	binary.NativeEndian.PutUint32(up[8:], syscall.IFF_UP)
	binary.NativeEndian.PutUint32(up[12:], syscall.IFF_UP)
	if err := change(s, syscall.RTM_NEWLINK, 0, up); err != nil {
		return fmt.Errorf("start the loopback card: %w", err)
	}
	return nil
}

// change sends one netlink request and waits for the answer.
func change(socket int, kind, flags uint16, body []byte) error {
	m := binary.NativeEndian.AppendUint32(nil, uint32(syscall.SizeofNlMsghdr+len(body)))
	m = binary.NativeEndian.AppendUint16(m, kind)
	m = binary.NativeEndian.AppendUint16(m, flags|syscall.NLM_F_REQUEST|syscall.NLM_F_ACK)
	m = binary.NativeEndian.AppendUint32(m, 1)
	m = binary.NativeEndian.AppendUint32(m, 0)
	if err := syscall.Sendto(socket, append(m, body...), 0, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK}); err != nil {
		return err
	}
	answer := make([]byte, 4096)
	n, _, err := syscall.Recvfrom(socket, answer, 0)
	if err != nil {
		return err
	}
	messages, err := syscall.ParseNetlinkMessage(answer[:n])
	if err != nil {
		return err
	}
	for _, m := range messages {
		if m.Header.Type == syscall.NLMSG_ERROR && len(m.Data) >= 4 {
			if code := int32(binary.NativeEndian.Uint32(m.Data)); code != 0 {
				return syscall.Errno(-code)
			}
		}
	}
	return nil
}
