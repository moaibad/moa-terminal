package ports

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"moa/proto"
)

// x/sys/windows does not wrap GetExtendedTcpTable.
var procGetExtendedTcpTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

const (
	tcpTableOwnerPidListener = 3 // TCP_TABLE_OWNER_PID_LISTENER
	tcpStateListen           = 2 // MIB_TCP_STATE_LISTEN

	// MIB_TCPROW_OWNER_PID: state, local addr, local port, remote addr,
	// remote port, pid — six DWORDs.
	tcp4RowSize = 24
	// MIB_TCP6ROW_OWNER_PID: local addr[16], scope, port, remote addr[16],
	// scope, port, state, pid.
	tcp6RowSize = 56
)

// tcpListeners reads the listening sockets of one address family
// (windows.AF_INET or AF_INET6) with their owning PIDs.
func tcpListeners(af uint32) ([]proto.ListeningPort, error) {
	size := uint32(16 << 10)
	for range 5 {
		buf := make([]byte, size)
		r, _, _ := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)), 0, uintptr(af), tcpTableOwnerPidListener, 0)
		switch syscall.Errno(r) {
		case 0:
			if af == windows.AF_INET6 {
				return parseTCP6Table(buf)
			}
			return parseTCP4Table(buf)
		case windows.ERROR_INSUFFICIENT_BUFFER:
			size += 4 << 10 // sockets may open between the two calls
		default:
			return nil, fmt.Errorf("GetExtendedTcpTable: %w", syscall.Errno(r))
		}
	}
	return nil, fmt.Errorf("GetExtendedTcpTable: table keeps growing")
}

// parseTCP4Table reads MIB_TCPTABLE_OWNER_PID: a DWORD count, then rows.
func parseTCP4Table(b []byte) ([]proto.ListeningPort, error) {
	rows, err := tableRows(b, tcp4RowSize)
	if err != nil {
		return nil, err
	}
	out := make([]proto.ListeningPort, 0, len(rows))
	for _, r := range rows {
		if binary.LittleEndian.Uint32(r[0:]) != tcpStateListen {
			continue
		}
		out = append(out, proto.ListeningPort{
			Port:    portFromDword(r[8:]),
			PID:     int(binary.LittleEndian.Uint32(r[20:])),
			Address: netip.AddrFrom4([4]byte(r[4:8])).String(),
		})
	}
	return out, nil
}

// parseTCP6Table reads MIB_TCP6TABLE_OWNER_PID.
func parseTCP6Table(b []byte) ([]proto.ListeningPort, error) {
	rows, err := tableRows(b, tcp6RowSize)
	if err != nil {
		return nil, err
	}
	out := make([]proto.ListeningPort, 0, len(rows))
	for _, r := range rows {
		if binary.LittleEndian.Uint32(r[48:]) != tcpStateListen {
			continue
		}
		out = append(out, proto.ListeningPort{
			Port:    portFromDword(r[20:]),
			PID:     int(binary.LittleEndian.Uint32(r[52:])),
			Address: netip.AddrFrom16([16]byte(r[0:16])).String(),
		})
	}
	return out, nil
}

func tableRows(b []byte, rowSize int) ([][]byte, error) {
	if len(b) < 4 {
		return nil, fmt.Errorf("tcp table: %d bytes", len(b))
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n > (len(b)-4)/rowSize {
		return nil, fmt.Errorf("tcp table: %d rows do not fit in %d bytes", n, len(b))
	}
	rows := make([][]byte, n)
	for i := range rows {
		off := 4 + i*rowSize
		rows[i] = b[off : off+rowSize]
	}
	return rows, nil
}

// portFromDword: the port sits in the DWORD's first two bytes in network
// byte order.
func portFromDword(b []byte) int { return int(b[0])<<8 | int(b[1]) }
