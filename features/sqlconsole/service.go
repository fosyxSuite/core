package sqlconsole

import (
	"context"
	"errors"
	"fmt"

	"fosyx-platform/features/dbclusters"
)

// connectExecutor opent de pool voor cluster c als gebruiker user op database db. Geeft (executor, wachtwoord, fout).
// Stappen: nodes, err := rt.Clusters.ListNodesByCluster(ctx, c.ID) (fout teruggeven); hosts := HostsOf(nodes); geen hosts:
// ErrClusterNotReady. secret := ""; is user == c.DBUser: secret, err = rt.OpenSecret(c.PasswordCipher); bij een fout
// errors.New("cannot open database password") (nooit de oorspronkelijke fout of het cijfer). ex, err := rt.Connector.Open(ctx,
// BuildDSN(hosts, user, secret, db)); bij een fout fmt.Errorf("%w: %s", ErrConnectFailed, RedactSecret(err.Error(), secret))
// (dus 502 en zonder wachtwoord). Anders return ex, secret, nil. Voor user == AdminUser is het wachtwoord leeg.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/service.go: connectExecutor; pas aan aan Runtime.
func connectExecutor(ctx context.Context, rt Runtime, c dbclusters.Cluster, db, user string) (Executor, string, error) {
	nodes, err := rt.Clusters.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return nil, "", err
	}
	hosts := HostsOf(nodes)
	if len(hosts) == 0 {
		return nil, "", ErrClusterNotReady
	}
	secret := ""
	if user == c.DBUser && user != AdminUser {
		secret, err = rt.OpenSecret(c.PasswordCipher)
		if err != nil {
			return nil, "", errors.New("cannot open database password")
		}
	}
	ex, err := rt.Connector.Open(ctx, BuildDSN(hosts, user, secret, db))
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s", ErrConnectFailed, RedactSecret(err.Error(), secret))
	}
	return ex, secret, nil
}
