package ports

import (
	"errors"
	"math/bits"
	"math/rand/v2"
	"net"
	"strconv"
	"sync"
	"time"

	"k8s.io/utils/clock"

	"github.com/fatedier/frp/pkg/config/types"
)

const (
	MinPort                    = 1
	MaxPort                    = 65535
	MaxPortReservedDuration    = time.Duration(24) * time.Hour
	CleanReservedPortsInterval = time.Hour

	maxTryTimes = 5
)

var (
	ErrPortAlreadyUsed = errors.New("port already used")
	ErrPortNotAllowed  = errors.New("port not allowed")
	ErrPortUnAvailable = errors.New("port unavailable")
	ErrNoAvailablePort = errors.New("no available port")
)

type PortCtx struct {
	ProxyName  string
	Port       int
	Closed     bool
	UpdateTime time.Time
	tunnelID   string // Only the authorized ID, never the tunnel key.
}

type portSet [1024]uint64

func (s *portSet) set(port int) {
	s[port/64] |= 1 << (port % 64)
}

func (s *portSet) clear(port int) {
	s[port/64] &^= 1 << (port % 64)
}

func (s *portSet) has(port int) bool {
	return s[port/64]&(1<<(port%64)) != 0
}

type Manager struct {
	reservedPorts map[string]*PortCtx
	usedPorts     map[int]*PortCtx
	allowed       portSet
	free          portSet
	probing       portSet
	minRandomPort int
	maxRandomPort int

	bindAddr string
	netType  string
	probeFn  func(int) bool // Optional test hook set before the first Acquire.
	clock    clock.WithTicker
	mu       sync.Mutex

	stopCh    chan struct{}
	doneCh    chan struct{}
	closeOnce sync.Once
}

func NewManager(netType string, bindAddr string, allowPorts []types.PortsRange) *Manager {
	return newManagerWithClock(netType, bindAddr, allowPorts, clock.RealClock{})
}

func newManagerWithClock(netType string, bindAddr string, allowPorts []types.PortsRange, clk clock.WithTicker) *Manager {
	if clk == nil {
		clk = clock.RealClock{}
	}
	pm := &Manager{
		reservedPorts: make(map[string]*PortCtx),
		usedPorts:     make(map[int]*PortCtx),
		bindAddr:      bindAddr,
		netType:       netType,
		clock:         clk,
		stopCh:        make(chan struct{}),
		doneCh:        make(chan struct{}),
	}
	pm.SetAllowedPorts(allowPorts)
	go pm.cleanReservedPortsWorker()
	return pm
}

// SetAllowedPorts replaces the policy for new allocations without revoking
// active ports or forgetting reservations. An empty policy allows all ports.
func (pm *Manager) SetAllowedPorts(allowPorts []types.PortsRange) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if len(allowPorts) == 0 {
		for i := range pm.allowed {
			pm.allowed[i] = ^uint64(0)
		}
		pm.allowed.clear(0)
		// Privileged ports are still available for explicit requests.
		pm.minRandomPort, pm.maxRandomPort = 1024, MaxPort
	} else {
		pm.allowed = portSet{}
		pm.minRandomPort, pm.maxRandomPort = MaxPort, 0
		for _, pair := range allowPorts {
			start, end := pair.Start, pair.End
			if pair.Single != 0 {
				start, end = pair.Single, pair.Single
			}
			start, end = max(start, MinPort), min(end, MaxPort)
			if start > end {
				continue
			}
			pm.minRandomPort = min(pm.minRandomPort, start)
			pm.maxRandomPort = max(pm.maxRandomPort, end)
			for p := start; p <= end; p++ {
				pm.allowed.set(p)
			}
		}
	}
	for i := range pm.free {
		pm.free[i] = pm.allowed[i] &^ pm.probing[i]
	}
	for port := range pm.usedPorts {
		pm.free.clear(port)
	}
}

// IsAllowed checks the current policy regardless of whether the port is in use.
func (pm *Manager) IsAllowed(port int) bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.isAllowedLocked(port)
}

// IsAvailable reports whether a port is in the pool and not claimed by a proxy.
func (pm *Manager) IsAvailable(port int) bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.isAllowedLocked(port) && pm.free.has(port)
}

// CanBind checks both the pool and the OS on the proxy's actual bind address.
// The caller serializes issuance with registration. This is not a reservation:
// acquisition must still bind the port when the client connects.
func (pm *Manager) CanBind(port int) bool {
	return pm.IsAvailable(port) && pm.isPortAvailable(port)
}

// TunnelOwner reports a live claim, not a probe or a closed reservation.
// A legacy proxy has an empty tunnel ID but still owns the port.
func (pm *Manager) TunnelOwner(port int) (string, bool) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	ctx := pm.usedPorts[port]
	if ctx == nil {
		return "", false
	}
	return ctx.tunnelID, true
}

func (pm *Manager) isAllowedLocked(port int) bool {
	return port >= MinPort && port <= MaxPort && pm.allowed.has(port)
}

func (pm *Manager) Acquire(name string, port int) (int, error) {
	return pm.AcquireWithTunnel(name, port, "")
}

// AcquireWithTunnel records the binding alongside the successful claim.
func (pm *Manager) AcquireWithTunnel(name string, port int, tunnelID string) (int, error) {
	return pm.acquire(name, port, tunnelID, pm.isPortAvailable)
}

// AcquireUDP keeps the successfully bound socket. Closing a probe and immediately
// rebinding the same address can fail on Windows even when the port was free.
func (pm *Manager) AcquireUDP(name string, port int) (int, *net.UDPConn, error) {
	return pm.AcquireUDPWithTunnel(name, port, "")
}

// AcquireUDPWithTunnel records the binding while retaining the UDP listener.
func (pm *Manager) AcquireUDPWithTunnel(name string, port int, tunnelID string) (int, *net.UDPConn, error) {
	if pm.netType != "udp" {
		return 0, nil, errors.New("AcquireUDP requires a UDP port manager")
	}
	var conn *net.UDPConn
	closePending := func() {
		if conn != nil {
			_ = conn.Close()
		}
	}
	bound, err := pm.acquire(name, port, tunnelID, func(p int) bool {
		// A policy change during an unlocked bind may force another attempt.
		closePending()
		conn = pm.listenUDP(p)
		return conn != nil
	})
	if err != nil {
		closePending()
		return 0, nil, err
	}
	return bound, conn, nil
}

func (pm *Manager) acquire(name string, port int, tunnelID string, probe func(int) bool) (int, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if port != 0 {
		if !pm.isAllowedLocked(port) {
			return 0, ErrPortNotAllowed
		}
		if !pm.free.has(port) {
			return 0, ErrPortAlreadyUsed
		}
		if err := pm.probeAndAcquireLocked(name, port, tunnelID, probe); err != nil {
			return 0, err
		}
		return port, nil
	}

	// A reservation gets one attempt before the random probes.
	tried := make([]int, 0, maxTryTimes+1)
	if ctx := pm.reservedPorts[name]; ctx != nil && pm.free.has(ctx.Port) {
		if pm.probeAndAcquireLocked(name, ctx.Port, tunnelID, probe) == nil {
			return ctx.Port, nil
		}
		tried = append(tried, ctx.Port)
	}
	for range maxTryTimes {
		port = pm.randomPortLocked(tried)
		if port == 0 {
			break
		}
		if pm.probeAndAcquireLocked(name, port, tunnelID, probe) == nil {
			return port, nil
		}
		tried = append(tried, port)
	}
	return 0, ErrNoAvailablePort
}

func (pm *Manager) randomPortLocked(tried []int) int {
	if pm.minRandomPort > pm.maxRandomPort {
		return 0
	}
	start := pm.minRandomPort + rand.IntN(pm.maxRandomPort-pm.minRandomPort+1)
	last := pm.maxRandomPort / 64
	wordCount := last - pm.minRandomPort/64 + 1
	var port, total int
	for offset := range wordCount {
		i := start/64 + offset
		if i > last {
			i -= wordCount
		}
		word := pm.free[i]
		for _, p := range tried {
			if p/64 == i {
				word &^= 1 << (p % 64)
			}
		}
		if word == 0 {
			continue
		}
		if offset == 0 && word&(1<<(start%64)) != 0 {
			return start
		}

		// On a miss, use reservoir sampling weighted by the number of free
		// bits in each word. This avoids favoring ports after large gaps.
		n := bits.OnesCount64(word)
		total += n
		if k := rand.IntN(total); k < n {
			for range k {
				word &= word - 1
			}
			port = i*64 + bits.TrailingZeros64(word)
		}
	}
	return port
}

// Keep in-flight probes separate from usedPorts so neither Release nor a
// policy update can free the port while the socket probe runs unlocked.
func (pm *Manager) probeAndAcquireLocked(name string, port int, tunnelID string, probe func(int) bool) error {
	pm.free.clear(port)
	pm.probing.set(port)
	pm.mu.Unlock()
	available := probe(port)
	pm.mu.Lock()
	pm.probing.clear(port)
	if !pm.allowed.has(port) {
		return ErrPortNotAllowed
	}
	if !available {
		pm.free.set(port)
		return ErrPortUnAvailable
	}

	ctx := &PortCtx{ProxyName: name, Port: port, UpdateTime: pm.clock.Now(), tunnelID: tunnelID}
	pm.usedPorts[port] = ctx
	pm.reservedPorts[name] = ctx
	return nil
}

func (pm *Manager) listenUDP(port int) *net.UDPConn {
	addr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(pm.bindAddr, strconv.Itoa(port)))
	if err != nil {
		return nil
	}
	conn, _ := net.ListenUDP("udp", addr)
	return conn
}

// Acquire probes and closes the socket. UDP proxies use AcquireUDP instead
// to retain the listener and avoid a second bind.
func (pm *Manager) isPortAvailable(port int) bool {
	if pm.probeFn != nil {
		return pm.probeFn(port)
	}
	if pm.netType == "udp" {
		conn := pm.listenUDP(port)
		if conn == nil {
			return false
		}
		_ = conn.Close()
		return true
	}
	l, err := net.Listen(pm.netType, net.JoinHostPort(pm.bindAddr, strconv.Itoa(port)))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

func (pm *Manager) Release(port int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if ctx, ok := pm.usedPorts[port]; ok {
		if pm.allowed.has(port) {
			pm.free.set(port)
		}
		delete(pm.usedPorts, port)
		ctx.Closed = true
		ctx.UpdateTime = pm.clock.Now()
	}
}

// Close stops reservation cleanup. Acquiring and releasing ports remains safe.
func (pm *Manager) Close() {
	pm.closeOnce.Do(func() {
		if pm.stopCh != nil {
			close(pm.stopCh)
			<-pm.doneCh
		}
	})
}

func (pm *Manager) cleanReservedPortsWorker() {
	defer close(pm.doneCh)
	ticker := pm.clock.NewTicker(CleanReservedPortsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C():
			pm.cleanReservedPortsOnce()
		case <-pm.stopCh:
			return
		}
	}
}

func (pm *Manager) cleanReservedPortsOnce() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	for name, ctx := range pm.reservedPorts {
		if ctx.Closed && pm.clock.Since(ctx.UpdateTime) > MaxPortReservedDuration {
			delete(pm.reservedPorts, name)
		}
	}
}
