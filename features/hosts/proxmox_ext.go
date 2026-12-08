package hosts

import "context"

// nodeFor geeft c.Node als die gevuld is, anders de eerste node uit GET /nodes (leeg: ErrHostUnreachable).
func (p *ProxmoxAPI) nodeFor(ctx context.Context, c Conn) (string, error) {
	if c.Node != "" {
		return c.Node, nil
	}
	nodes, err := p.Nodes(ctx, c)
	if err != nil {
		return "", err
	}
	if len(nodes) == 0 {
		return "", ErrHostUnreachable
	}
	return nodes[0], nil
}

// Nodes geeft de namen van alle nodes uit GET /nodes, zonder lege namen.
func (p *ProxmoxAPI) Nodes(ctx context.Context, c Conn) ([]string, error) {
	var rows []struct {
		Node string `json:"node"`
	}
	if err := p.get(ctx, c, "/nodes", &rows); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Node != "" {
			out = append(out, r.Node)
		}
	}
	return out, nil
}

// History leest rrddata van het laatste uur van de gekozen node.
func (p *ProxmoxAPI) History(ctx context.Context, c Conn) ([]HistoryPoint, error) {
	node, err := p.nodeFor(ctx, c)
	if err != nil {
		return nil, err
	}
	var rows []RRDPoint
	if err := p.get(ctx, c, "/nodes/"+node+"/rrddata?timeframe=hour", &rows); err != nil {
		return nil, err
	}
	return HistoryFromRRD(rows), nil
}

var (
	_ NodeLister     = (*ProxmoxAPI)(nil)
	_ HistoryAdapter = (*ProxmoxAPI)(nil)
)
