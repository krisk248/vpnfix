package state

// NetworkState holds the backup of network configurations before changes
type NetworkState struct {
	Routes           []RouteBackup
	DNS              []DNSBackup
	MTU              []MTUBackup
	DisabledAdapters []string
}

// RouteBackup stores information about an added route for reverting
type RouteBackup struct {
	IP      string
	Gateway string
}

// DNSBackup stores original DNS configuration for an adapter
type DNSBackup struct {
	Adapter         string
	OriginalServers []string
	WasDHCP         bool
}

// MTUBackup stores original MTU value for an adapter
type MTUBackup struct {
	Adapter       string
	OriginalValue int
}

// NewNetworkState creates a new empty network state
func NewNetworkState() *NetworkState {
	return &NetworkState{
		Routes:           make([]RouteBackup, 0),
		DNS:              make([]DNSBackup, 0),
		MTU:              make([]MTUBackup, 0),
		DisabledAdapters: make([]string, 0),
	}
}

// AddRoute adds a route to the backup state
func (s *NetworkState) AddRoute(ip, gateway string) {
	s.Routes = append(s.Routes, RouteBackup{
		IP:      ip,
		Gateway: gateway,
	})
}

// AddDNS adds DNS configuration backup
func (s *NetworkState) AddDNS(adapter string, originalServers []string) {
	s.DNS = append(s.DNS, DNSBackup{
		Adapter:         adapter,
		OriginalServers: originalServers,
		WasDHCP:         len(originalServers) == 0,
	})
}

// AddMTU adds MTU configuration backup
func (s *NetworkState) AddMTU(adapter string, originalValue int) {
	s.MTU = append(s.MTU, MTUBackup{
		Adapter:       adapter,
		OriginalValue: originalValue,
	})
}

// AddDisabledAdapter adds an adapter that was disabled
func (s *NetworkState) AddDisabledAdapter(name string) {
	s.DisabledAdapters = append(s.DisabledAdapters, name)
}

// HasChanges returns true if any changes have been recorded
func (s *NetworkState) HasChanges() bool {
	return len(s.Routes) > 0 ||
		len(s.DNS) > 0 ||
		len(s.MTU) > 0 ||
		len(s.DisabledAdapters) > 0
}

// Clear removes all recorded changes
func (s *NetworkState) Clear() {
	s.Routes = make([]RouteBackup, 0)
	s.DNS = make([]DNSBackup, 0)
	s.MTU = make([]MTUBackup, 0)
	s.DisabledAdapters = make([]string, 0)
}
