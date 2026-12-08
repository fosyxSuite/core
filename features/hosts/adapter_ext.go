package hosts

import "context"

// NodeLister is optioneel voor een Adapter: de namen van de nodes van de host.
type NodeLister interface {
	Nodes(ctx context.Context, c Conn) ([]string, error)
}

// HistoryAdapter is optioneel voor een Adapter: het verloop van het laatste uur (rrddata, timeframe=hour) van node c.Node.
type HistoryAdapter interface {
	History(ctx context.Context, c Conn) ([]HistoryPoint, error)
}

// listNodes geeft de nodes als de adapter NodeLister is, anders nil zonder fout.
func listNodes(ctx context.Context, a Adapter, c Conn) ([]string, error) {
	l, ok := a.(NodeLister)
	if !ok {
		return nil, nil
	}
	return l.Nodes(ctx, c)
}
