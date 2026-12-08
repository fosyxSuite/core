package dbclusters

import (
	"errors"
	"fmt"
	"strings"
)

// TargetStatus geeft de clusterstatus na een geslaagde start/stop van alle nodes: OpStart -> StatusRunning,
// OpStop -> StatusStopped, anders "".
func TargetStatus(op string) string {
	switch op {
	case OpStart:
		return StatusRunning
	case OpStop:
		return StatusStopped
	}
	return ""
}

// NodeStatusFor geeft de nodestatus na een geslaagde actie: OpStart -> NodeRunning, OpStop -> NodeStopped, anders "".
func NodeStatusFor(op string) string {
	switch op {
	case OpStart:
		return NodeRunning
	case OpStop:
		return NodeStopped
	}
	return ""
}

// CheckLifecycle controleert of op (OpStart/OpStop/OpDelete) is toegestaan bij clusterstatus status; anders ErrInvalidTransition.
// OpStart: alleen vanuit StatusStopped. OpStop: vanuit StatusRunning of StatusDegraded.
// OpDelete: vanuit alles behalve StatusProvisioning en StatusDeleting. Onbekende op: ErrInvalidTransition.
func CheckLifecycle(status, op string) error {
	allowed := false
	switch op {
	case OpStart:
		allowed = status == StatusStopped
	case OpStop:
		allowed = status == StatusRunning || status == StatusDegraded
	case OpDelete:
		allowed = status != StatusProvisioning && status != StatusDeleting
	}
	if !allowed {
		return ErrInvalidTransition
	}
	return nil
}

// CheckNodeAction controleert een actie op één node; anders ErrInvalidTransition.
// OpStart: nodeStatus == NodeStopped en clusterStatus StatusDegraded of StatusStopped.
// OpStop: nodeStatus != NodeStopped en clusterStatus StatusRunning of StatusDegraded. Andere op (ook OpDelete): ErrInvalidTransition.
func CheckNodeAction(clusterStatus, nodeStatus, op string) error {
	switch op {
	case OpStart:
		if nodeStatus == NodeStopped && (clusterStatus == StatusDegraded || clusterStatus == StatusStopped) {
			return nil
		}
	case OpStop:
		if nodeStatus != NodeStopped && (clusterStatus == StatusRunning || clusterStatus == StatusDegraded) {
			return nil
		}
	}
	return ErrInvalidTransition
}

// ClusterStatusFromNodes leidt de clusterstatus af: geen nodes "", alle NodeStopped -> StatusStopped,
// alle andere (RUNNING of PENDING) en minstens één NodeRunning -> StatusRunning, een mix van NodeStopped
// met niet-gestopte nodes -> StatusDegraded.
func ClusterStatusFromNodes(nodes []Node) string {
	if len(nodes) == 0 {
		return ""
	}
	stopped, running := 0, 0
	for _, n := range nodes {
		switch n.Status {
		case NodeStopped:
			stopped++
		case NodeRunning:
			running++
		}
	}
	switch {
	case stopped == len(nodes):
		return StatusStopped
	case stopped > 0:
		return StatusDegraded
	case running > 0:
		return StatusRunning
	default:
		return StatusProvisioning
	}
}

// ValidateIdent controleert een database- of gebruikersnaam (kind is "database" of "user", alleen voor de foutmelding).
// Geldig: 1-63 tekens, ASCII, begint met een kleine letter, verder kleine letters, cijfers en '_'; niet "postgres", "yugabyte",
// "template0", "template1", "public"; geen prefix "pg_" of "yb_". Ongeldig: fmt.Errorf("%w: %s", ErrBadIdentifier, kind).
func ValidateIdent(kind, name string) error {
	fail := func() error {
		return fmt.Errorf("%w: %s", ErrBadIdentifier, kind)
	}
	if len(name) < 1 || len(name) > 63 {
		return fail()
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		lower := c >= 'a' && c <= 'z'
		digit := c >= '0' && c <= '9'
		if i == 0 && !lower {
			return fail()
		}
		if !lower && !digit && c != '_' {
			return fail()
		}
	}
	switch name {
	case "postgres", "yugabyte", "template0", "template1", "public":
		return fail()
	}
	if strings.HasPrefix(name, "pg_") || strings.HasPrefix(name, "yb_") {
		return fail()
	}
	return nil
}

// QuoteIdent geeft name tussen dubbele aanhalingstekens (`"crm"`) na ValidateIdent("name", name); bij een fout ("", err).
func QuoteIdent(name string) (string, error) {
	if err := ValidateIdent("name", name); err != nil {
		return "", err
	}
	return `"` + name + `"`, nil
}

// GenerateDBPassword maakt een wachtwoord van PasswordLen tekens: teken i = PasswordAlphabet[int(rnd[i]) % len(PasswordAlphabet)].
// Zijn er minder dan PasswordLen bytes: "".
func GenerateDBPassword(rnd []byte) string {
	if len(rnd) < PasswordLen {
		return ""
	}
	out := make([]byte, PasswordLen)
	for i := 0; i < PasswordLen; i++ {
		out[i] = PasswordAlphabet[int(rnd[i])%len(PasswordAlphabet)]
	}
	return string(out)
}

// DBStatements geeft de twee SQL-statements [CREATE ROLE, CREATE DATABASE]:
// `CREATE ROLE "<user>" LOGIN PASSWORD '<password>'` en `CREATE DATABASE "<db>" OWNER "<user>"` (namen via QuoteIdent).
// Ongeldige namen of een leeg wachtwoord, of een wachtwoord met een ' of \ of niet uit PasswordAlphabet-achtige tekens
// (alleen letters en cijfers toegestaan): (nil, fout).
func DBStatements(db, user, password string) ([]string, error) {
	if password == "" {
		return nil, errors.New("empty password")
	}
	for i := 0; i < len(password); i++ {
		c := password[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return nil, errors.New("password contains disallowed characters")
		}
	}
	qUser, err := QuoteIdent(user)
	if err != nil {
		return nil, err
	}
	qDB, err := QuoteIdent(db)
	if err != nil {
		return nil, err
	}
	return []string{
		"CREATE ROLE " + qUser + " LOGIN PASSWORD '" + password + "'",
		"CREATE DATABASE " + qDB + " OWNER " + qUser,
	}, nil
}
