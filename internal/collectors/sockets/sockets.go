// Package sockets lists TCP and UDP sockets like `ss -tuanpe` does, by reading /proc.
package sockets

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

type Socket struct {
	Protocol   string `json:"protocol"` // "tcp" or "udp"
	Family     int    `json:"family"`   // 4 or 6
	State      string `json:"state"`    // ss state names: "LISTEN", "ESTAB", "UNCONN", ...
	LocalAddr  string `json:"localAddr"`
	LocalPort  uint16 `json:"localPort"`
	RemoteAddr string `json:"remoteAddr"`
	RemotePort uint16 `json:"remotePort"`
	RecvQ      uint64 `json:"recvQ"`
	SendQ      uint64 `json:"sendQ"`
	UID        int    `json:"uid"`
	User       string `json:"user"`
	Inode      uint64 `json:"inode"`
	// Owning process, 0 if unknown: processes of other users are only visible to root
	PID     int    `json:"pid"`
	Process string `json:"process,omitempty"`
}

// Hex state codes from include/net/tcp_states.h, named like ss names them
var tcpStates = map[string]string{
	"01": "ESTAB",
	"02": "SYN-SENT",
	"03": "SYN-RECV",
	"04": "FIN-WAIT-1",
	"05": "FIN-WAIT-2",
	"06": "TIME-WAIT",
	"07": "CLOSE",
	"08": "CLOSE-WAIT",
	"09": "LAST-ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
}

var sources = []struct {
	file     string
	protocol string
	family   int
}{
	{"/proc/net/tcp", "tcp", 4},
	{"/proc/net/tcp6", "tcp", 6},
	{"/proc/net/udp", "udp", 4},
	{"/proc/net/udp6", "udp", 6},
}

// List returns all TCP and UDP sockets of the host's network namespace.
func List() ([]Socket, error) {
	var sockets []Socket
	for _, source := range sources {
		list, err := parseFile(source.file, source.protocol, source.family)
		if err != nil {
			// IPv6 may be disabled
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		sockets = append(sockets, list...)
	}

	processes := socketProcesses()
	users := make(map[int]string)
	for i := range sockets {
		s := &sockets[i]
		if p, ok := processes[s.Inode]; ok {
			s.PID = p.pid
			s.Process = p.name
		}
		name, ok := users[s.UID]
		if !ok {
			name = strconv.Itoa(s.UID)
			if u, err := user.LookupId(name); err == nil {
				name = u.Username
			}
			users[s.UID] = name
		}
		s.User = name
	}
	return sockets, nil
}

// parseFile parses a /proc/net/{tcp,udp}{,6} table. Line format (see proc_net_tcp.rst):
//
//	sl  local_address rem_address   st tx_queue:rx_queue tr:tm->when retrnsmt   uid  timeout inode
//	0: 0100007F:0277 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12345 ...
func parseFile(path, protocol string, family int) ([]Socket, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var sockets []Socket
	scanner := bufio.NewScanner(f)
	scanner.Scan() // Header
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}
		localAddr, localPort, err1 := parseAddr(fields[1])
		remoteAddr, remotePort, err2 := parseAddr(fields[2])
		txQueue, rxQueue, _ := strings.Cut(fields[4], ":")
		sendQ, err3 := strconv.ParseUint(txQueue, 16, 64)
		recvQ, err4 := strconv.ParseUint(rxQueue, 16, 64)
		uid, err5 := strconv.Atoi(fields[7])
		inode, err6 := strconv.ParseUint(fields[9], 10, 64)
		if err := firstError(err1, err2, err3, err4, err5, err6); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		sockets = append(sockets, Socket{
			Protocol:   protocol,
			Family:     family,
			State:      state(protocol, fields[3]),
			LocalAddr:  localAddr,
			LocalPort:  localPort,
			RemoteAddr: remoteAddr,
			RemotePort: remotePort,
			RecvQ:      recvQ,
			SendQ:      sendQ,
			UID:        uid,
			Inode:      inode,
		})
	}
	return sockets, scanner.Err()
}

func state(protocol, code string) string {
	// UDP reuses TCP state codes: unconnected sockets are "CLOSE"
	if protocol == "udp" && code == "07" {
		return "UNCONN"
	}
	if name, ok := tcpStates[code]; ok {
		return name
	}
	return code
}

// parseAddr parses "0100007F:0277" into "127.0.0.1" and 631. The address is printed
// as 32-bit words in host byte order, so every word is converted back to network order.
func parseAddr(s string) (string, uint16, error) {
	hexAddr, hexPort, ok := strings.Cut(s, ":")
	if !ok {
		return "", 0, fmt.Errorf("invalid address %q", s)
	}
	port, err := strconv.ParseUint(hexPort, 16, 16)
	if err != nil {
		return "", 0, err
	}
	raw, err := hex.DecodeString(hexAddr)
	if err != nil || (len(raw) != 4 && len(raw) != 16) {
		return "", 0, fmt.Errorf("invalid address %q", s)
	}
	for i := 0; i < len(raw); i += 4 {
		word := binary.BigEndian.Uint32(raw[i:])
		binary.NativeEndian.PutUint32(raw[i:], word)
	}

	addr, _ := netip.AddrFromSlice(raw)
	// IPv4 sockets listening on IPv6 sockets show up as ::ffff:a.b.c.d
	return addr.Unmap().String(), uint16(port), nil
}

type process struct {
	pid  int
	name string
}

// socketProcesses maps socket inodes to the processes holding them, by reading the
// /proc/<pid>/fd links. Unreadable processes are skipped.
func socketProcesses() map[uint64]process {
	result := make(map[uint64]process)
	pidDirs, _ := filepath.Glob("/proc/[0-9]*")
	for _, dir := range pidDirs {
		pid, err := strconv.Atoi(filepath.Base(dir))
		if err != nil {
			continue
		}
		fds, err := os.ReadDir(filepath.Join(dir, "fd"))
		if err != nil {
			continue
		}
		var name string
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(dir, "fd", fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode, err := strconv.ParseUint(link[len("socket:["):len(link)-1], 10, 64)
			if err != nil {
				continue
			}
			if name == "" {
				comm, _ := os.ReadFile(filepath.Join(dir, "comm"))
				name = strings.TrimSpace(string(comm))
			}
			// Sockets shared by several processes (e.g. after fork) keep the first one
			if _, ok := result[inode]; !ok {
				result[inode] = process{pid: pid, name: name}
			}
		}
	}
	return result
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
