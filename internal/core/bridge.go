package core

import "context"
import "github.com/mesuke/velocity-go/internal/plugin"

type PluginBridge interface {
	Publish(Event) error
	Close() error
}

type RouteDecisionRequest struct {
	RemoteAddr       string `json:"remote_addr"`
	Username         string `json:"username"`
	ServerAddress    string `json:"server_address"`
	DefaultBackend   string `json:"default_backend"`
	CandidateBackend string `json:"candidate_backend"`
}

type RouteDecisionResponse struct {
	Backend string `json:"backend"`
	Reason  string `json:"reason,omitempty"`
}

type RouteDecider interface {
	DecideBackend(context.Context, RouteDecisionRequest) (RouteDecisionResponse, error)
}

type BridgeDiagnostics struct {
	PluginDir       string   `json:"plugin_dir"`
	LibDir          string   `json:"lib_dir"`
	LoadedListeners []string `json:"loaded_listeners"`
	FailedJars      []string `json:"failed_jars"`
	ListenerCount   int      `json:"listener_count"`
}

type DiagnosticsQuerier interface {
	QueryDiagnostics(context.Context) (BridgeDiagnostics, error)
}

type NoopBridge struct{}

func (NoopBridge) Publish(Event) error { return nil }
func (NoopBridge) Close() error        { return nil }
func (NoopBridge) DecideBackend(context.Context, RouteDecisionRequest) (RouteDecisionResponse, error) {
	return RouteDecisionResponse{}, nil
}
func (NoopBridge) QueryDiagnostics(context.Context) (BridgeDiagnostics, error) {
	return BridgeDiagnostics{}, nil
}

type BridgeHandshake struct {
	ProtocolVersion int               `json:"protocol_version"`
	Plugins         []plugin.Manifest `json:"plugins"`
}
