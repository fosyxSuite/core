package hosttoken

import (
	"context"
	"errors"
	"fmt"
)

// AdminClient is de Proxmox-API met beheerdersrechten. Fouten zijn altijd ErrAdminLogin, ErrHostUnreachable,
// CertError of ErrProxmoxFailed (nooit met geheimen in de tekst).
type AdminClient interface {
	Authenticate(ctx context.Context) error
	EnsureUser(ctx context.Context, userID string) error
	EnsureRole(ctx context.Context, role string, privs []string) error
	SetACL(ctx context.Context, path, role, userID string) error
	TokenExists(ctx context.Context, userID, tokenName string) (bool, error)
	DeleteToken(ctx context.Context, userID, tokenName string) error
	CreateToken(ctx context.Context, userID, tokenName string) (string, error)
	VerifyToken(ctx context.Context, tokenID, secret string) error
}

// Runtime is wat de actie naast Env nodig heeft; MountWith zet hem per verzoek in de context.
type Runtime struct {
	NewClient func(ClientSpec) AdminClient
	Log       func(string)
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.NewClient == nil {
		return Runtime{}, errors.New("hosttoken: runtime ontbreekt")
	}
	return rt, nil
}

// logf schrijft via rt.Log (of nergens). Geef nooit geheimen mee.
func (rt Runtime) logf(format string, args ...any) {
	if rt.Log != nil {
		rt.Log(fmt.Sprintf(format, args...))
	}
}
