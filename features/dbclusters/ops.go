package dbclusters

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"

	"fosyx-platform/features/hosts"
)

// hostConn geeft de verbindingsgegevens van de Core-host en controleert dat Proxmox bereikbaar is.
// (1) hs, err := rt.Hosts.ListHost(ctx, 1, 0); geen host: ErrHostUnreachable. (2) conn, err := hosts.ConnFor(rt.HostsRT, hs[0]);
// errors.Is(err, hosts.ErrNoKey) geeft die fout terug, andere fouten ErrHostUnreachable. (3) cctx met
// context.WithTimeout(ctx, hosts.CheckTimeout); rt.HostsRT.Adapter.Check(cctx, conn): elke fout geeft ErrHostUnreachable.
// Het token komt nooit in een fout of log.
func hostConn(ctx context.Context, rt Runtime) (hosts.Conn, error) {
	hs, err := rt.Hosts.ListHost(ctx, 1, 0)
	if err != nil {
		return hosts.Conn{}, err
	}
	if len(hs) == 0 {
		return hosts.Conn{}, ErrHostUnreachable
	}
	conn, err := hosts.ConnFor(rt.HostsRT, hs[0])
	if err != nil {
		if errors.Is(err, hosts.ErrNoKey) {
			return hosts.Conn{}, err
		}
		return hosts.Conn{}, ErrHostUnreachable
	}
	cctx, cancel := context.WithTimeout(ctx, hosts.CheckTimeout)
	defer cancel()
	if err := rt.HostsRT.Adapter.Check(cctx, conn); err != nil {
		return hosts.Conn{}, ErrHostUnreachable
	}
	return conn, nil
}

// powerNodes voert op (OpStart/OpStop) uit op elke node met ContainerID > 0 via rt.Power.Do(ctx, conn, n.ContainerID, op),
// in volgorde van de nodes. Bij de eerste fout stoppen: geef het aantal al geslaagde nodes (done) en
// fmt.Errorf("%w: container %d %s: %v", ErrContainerAction, id, op, err). Nodes zonder container worden overgeslagen
// (tellen niet mee). Geen fout: (aantal uitgevoerde, nil).
// Neem over uit referentie/fosyxdbm/features/provision/lifecycle.go: powerNodes; pas aan aan rt.Power en het done-getal.
func powerNodes(ctx context.Context, rt Runtime, conn hosts.Conn, nodes []Node, op string) (int, error) {
	done := 0
	for _, n := range nodes {
		if n.ContainerID <= 0 {
			continue
		}
		if err := rt.Power.Do(ctx, conn, n.ContainerID, op); err != nil {
			return done, fmt.Errorf("%w: container %d %s: %v", ErrContainerAction, n.ContainerID, op, err)
		}
		done++
	}
	return done, nil
}

// changePower start of stopt alle nodes van c (op is OpStart of OpStop).
// (1) CheckLifecycle(c.Status, op) (fout ongewijzigd, niets gedaan); CheckTransition(c.Status, TargetStatus(op)).
// (2) nodes := env.Store.ListNodesByCluster; conn, err := hostConn(ctx, rt) (fout: status blijft). (3) done, err :=
// powerNodes(...). Bij een fout: is done == 0 dan blijft alles ongewijzigd; anders zet de eerste `done` nodes met
// ContainerID > 0 op NodeStatusFor(op), bewaar ze, zet c.Status = StatusFailed, c.UpdatedAt = env.Now(), UpdateCluster;
// geef in beide gevallen de fout terug. (4) Succes: alle nodes NodeStatusFor(op) bewaren (UpdateNode),
// c.Status = TargetStatus(op), c.UpdatedAt = env.Now(), UpdateCluster; return LifecycleResult{c.ID, status}.
// Neem over uit referentie/fosyxdbm/features/provision/lifecycle.go: changePower en setNodeStatuses.
func changePower(ctx context.Context, env Env, rt Runtime, c Cluster, op string) (LifecycleResult, error) {
	if err := CheckLifecycle(c.Status, op); err != nil {
		return LifecycleResult{}, err
	}
	target := TargetStatus(op)
	if err := CheckTransition(c.Status, target); err != nil {
		return LifecycleResult{}, err
	}
	nodes, err := env.Store.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return LifecycleResult{}, err
	}
	conn, err := hostConn(ctx, rt)
	if err != nil {
		return LifecycleResult{}, err
	}
	done, err := powerNodes(ctx, rt, conn, nodes, op)
	if err != nil {
		if done == 0 {
			return LifecycleResult{}, err
		}
		var applied []Node
		for _, n := range nodes {
			if len(applied) == done {
				break
			}
			if n.ContainerID > 0 {
				applied = append(applied, n)
			}
		}
		saveErr := setNodeStatuses(ctx, env.Store, applied, op)
		c.Status = StatusFailed
		c.UpdatedAt = env.Now()
		if e := env.Store.UpdateCluster(ctx, &c); e != nil && saveErr == nil {
			saveErr = e
		}
		return LifecycleResult{}, errors.Join(err, saveErr)
	}
	if err := setNodeStatuses(ctx, env.Store, nodes, op); err != nil {
		return LifecycleResult{}, err
	}
	c.Status = target
	c.UpdatedAt = env.Now()
	if err := env.Store.UpdateCluster(ctx, &c); err != nil {
		return LifecycleResult{}, err
	}
	return LifecycleResult{ClusterID: c.ID, Status: target}, nil
}

// setNodeStatuses zet de status van alle nodes op NodeStatusFor(op) en bewaart ze.
func setNodeStatuses(ctx context.Context, s Store, nodes []Node, op string) error {
	for i := range nodes {
		nodes[i].Status = NodeStatusFor(op)
		if err := s.UpdateNode(ctx, &nodes[i]); err != nil {
			return err
		}
	}
	return nil
}

// changeNodePower start of stopt één node van c (op is OpStart of OpStop).
// (1) nodes := env.Store.ListNodesByCluster(ctx, c.ID); zoek de node met ID nodeID; niet gevonden (ook als hij bij een
// ander cluster hoort): ErrNotFound. (2) CheckNodeAction(c.Status, n.Status, op). (3) conn, err := hostConn; _, err =
// powerNodes(ctx, rt, conn, []Node{n}, op); bij een fout blijft alles ongewijzigd. (4) n.Status = NodeStatusFor(op);
// UpdateNode. (5) target := ClusterStatusFromNodes(nodes met de nieuwe n); is target != "" en != c.Status: CheckTransition,
// c.Status = target, c.UpdatedAt = env.Now(), UpdateCluster. (6) return NodeLifecycleResult{c.ID, n.ID, n.Status, c.Status}.
// Neem over uit referentie/fosyxdbm/features/provision/node_power.go: changeNodePower.
func changeNodePower(ctx context.Context, env Env, rt Runtime, c Cluster, nodeID int64, op string) (NodeLifecycleResult, error) {
	nodes, err := env.Store.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	idx := -1
	for i := range nodes {
		if nodes[i].ID == nodeID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return NodeLifecycleResult{}, ErrNotFound
	}
	n := nodes[idx]
	if err := CheckNodeAction(c.Status, n.Status, op); err != nil {
		return NodeLifecycleResult{}, err
	}
	conn, err := hostConn(ctx, rt)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	if _, err := powerNodes(ctx, rt, conn, []Node{n}, op); err != nil {
		return NodeLifecycleResult{}, err
	}
	n.Status = NodeStatusFor(op)
	if err := env.Store.UpdateNode(ctx, &n); err != nil {
		return NodeLifecycleResult{}, err
	}
	nodes[idx] = n
	target := ClusterStatusFromNodes(nodes)
	if target != "" && target != c.Status {
		if err := CheckTransition(c.Status, target); err != nil {
			return NodeLifecycleResult{}, err
		}
		c.Status = target
		c.UpdatedAt = env.Now()
		if err := env.Store.UpdateCluster(ctx, &c); err != nil {
			return NodeLifecycleResult{}, err
		}
	}
	return NodeLifecycleResult{ClusterID: c.ID, NodeID: n.ID, NodeStatus: n.Status, ClusterStatus: c.Status}, nil
}

// removeCluster verwijdert c en de containers van alle nodes.
// (1) CheckLifecycle(c.Status, OpDelete); CheckTransition(c.Status, StatusDeleting). (2) conn, err := hostConn (fout:
// status blijft). (3) c.Status = StatusDeleting, UpdatedAt, UpdateCluster. (4) Per node met ContainerID > 0: eerst
// rt.Power.Do(OpStop) (fout negeren: container kan al gestopt zijn), dan rt.Power.Do(OpDelete). Bij een fout van OpDelete:
// c.Status = StatusFailed, UpdateCluster, return fmt.Errorf("%w: container %d delete: %v", ErrContainerAction, id, err).
// (5) Daarna env.Store.DeleteNode per node en DeleteCluster(c.ID). Het cluster staat dan niet meer in ListClusters.
func removeCluster(ctx context.Context, env Env, rt Runtime, c Cluster) error {
	if err := CheckLifecycle(c.Status, OpDelete); err != nil {
		return err
	}
	if err := CheckTransition(c.Status, StatusDeleting); err != nil {
		return err
	}
	conn, err := hostConn(ctx, rt)
	if err != nil {
		return err
	}
	nodes, err := env.Store.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return err
	}
	c.Status = StatusDeleting
	c.UpdatedAt = env.Now()
	if err := env.Store.UpdateCluster(ctx, &c); err != nil {
		return err
	}
	for _, n := range nodes {
		if n.ContainerID <= 0 {
			continue
		}
		// Een container kan al gestopt zijn; die fout negeren we bewust.
		_ = rt.Power.Do(ctx, conn, n.ContainerID, OpStop)
		if err := rt.Power.Do(ctx, conn, n.ContainerID, OpDelete); err != nil {
			werr := fmt.Errorf("%w: container %d delete: %v", ErrContainerAction, n.ContainerID, err)
			c.Status = StatusFailed
			c.UpdatedAt = env.Now()
			if e := env.Store.UpdateCluster(ctx, &c); e != nil {
				return errors.Join(werr, e)
			}
			return werr
		}
	}
	for _, n := range nodes {
		if err := env.Store.DeleteNode(ctx, n.ID); err != nil {
			return err
		}
	}
	return env.Store.DeleteCluster(ctx, c.ID)
}

// provisionDatabase maakt een database en eigenaar-gebruiker op c.
// (1) ValidateIdent("database", in.Database) en ("user", in.User): fout teruggeven (ErrBadIdentifier, 400), niets aangemaakt.
// (2) c.Status != StatusRunning: ErrNotRunning. (3) nodes := ListNodesByCluster; kies de eerste node met Status NodeRunning en IP != "";
// geen: ErrDatabaseAdmin. addr := net.JoinHostPort(node.IP, strconv.Itoa(YSQLPort)). (4) rt.SQL.Exists(ctx, addr,
// "SELECT 1 FROM pg_roles WHERE rolname = $1", user) en "SELECT 1 FROM pg_database WHERE datname = $1" met database: bestaat
// een van beide: ErrAlreadyExists; SQL-fout: log een melding ZONDER statements en ErrDatabaseAdmin. (5) password :=
// GenerateDBPassword(rt.Rand(PasswordLen)); stmts := DBStatements(db, user, password); elk met rt.SQL.Exec; fout: log
// zonder statement of wachtwoord en return ErrDatabaseAdmin (is de rol al gemaakt maar de database mislukt: best effort
// `DROP ROLE` via QuoteIdent). (6) return DatabaseCredentials{Database, User, Password, Host: node.IP, Port: YSQLPort}.
// Het wachtwoord wordt nergens bewaard of gelogd.
func provisionDatabase(ctx context.Context, env Env, rt Runtime, c Cluster, in CreateDatabaseInput) (DatabaseCredentials, error) {
	if err := ValidateIdent("database", in.Database); err != nil {
		return DatabaseCredentials{}, err
	}
	if err := ValidateIdent("user", in.User); err != nil {
		return DatabaseCredentials{}, err
	}
	if c.Status != StatusRunning {
		return DatabaseCredentials{}, ErrNotRunning
	}
	nodes, err := env.Store.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return DatabaseCredentials{}, err
	}
	idx := -1
	for i := range nodes {
		if nodes[i].Status == NodeRunning && nodes[i].IP != "" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return DatabaseCredentials{}, ErrDatabaseAdmin
	}
	node := nodes[idx]
	addr := net.JoinHostPort(node.IP, strconv.Itoa(YSQLPort))

	roleExists, err := rt.SQL.Exists(ctx, addr, "SELECT 1 FROM pg_roles WHERE rolname = $1", in.User)
	if err != nil {
		log.Printf("waarschuwing: controleren van gebruiker op cluster %d mislukt", c.ID)
		return DatabaseCredentials{}, ErrDatabaseAdmin
	}
	dbExists, err := rt.SQL.Exists(ctx, addr, "SELECT 1 FROM pg_database WHERE datname = $1", in.Database)
	if err != nil {
		log.Printf("waarschuwing: controleren van database op cluster %d mislukt", c.ID)
		return DatabaseCredentials{}, ErrDatabaseAdmin
	}
	if roleExists || dbExists {
		return DatabaseCredentials{}, ErrAlreadyExists
	}

	password := GenerateDBPassword(rt.Rand(PasswordLen))
	stmts, err := DBStatements(in.Database, in.User, password)
	if err != nil {
		log.Printf("waarschuwing: ongeldige invoer voor database op cluster %d", c.ID)
		return DatabaseCredentials{}, ErrDatabaseAdmin
	}
	for i, stmt := range stmts {
		if err := rt.SQL.Exec(ctx, addr, stmt); err != nil {
			log.Printf("waarschuwing: aanmaken database op cluster %d mislukt (stap %d)", c.ID, i+1)
			if i == 1 {
				// De rol bestaat al; ruim die best effort op.
				if q, qerr := QuoteIdent(in.User); qerr == nil {
					_ = rt.SQL.Exec(ctx, addr, "DROP ROLE "+q)
				}
			}
			return DatabaseCredentials{}, ErrDatabaseAdmin
		}
	}

	return DatabaseCredentials{
		Database: in.Database,
		User:     in.User,
		Password: password,
		Host:     node.IP,
		Port:     YSQLPort,
	}, nil
}
