package platform

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// redisOpts zijn de verbindingsinstellingen uit REDIS_URL.
type redisOpts struct {
	Addr     string // host:port
	Password string
	DB       int
	TLS      bool
}

// redisError is een foutantwoord van de Redis-server ("-ERR ...").
type redisError string

func (e redisError) Error() string { return "redis: " + string(e) }

// parseRedisURL leest "redis://[[user]:password@]host[:port][/db]" en "rediss://..." (TLS).
// Standaardpoort 6379, standaard db 0. Andere schema's, een lege host of een niet-numeriek of
// negatief db-pad geven een fout. De foutmelding noemt NOOIT het wachtwoord of de volledige URL.
// Voorbeelden: "redis://127.0.0.1:6379/2" → {Addr:"127.0.0.1:6379", DB:2};
// "redis://:geheim@cache/0" → {Addr:"cache:6379", Password:"geheim"}; "rediss://h" → TLS true.
func parseRedisURL(raw string) (redisOpts, error) {
	var opt redisOpts
	if raw == "" {
		return opt, errors.New("url is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return opt, fmt.Errorf("onbekende URL: %w", err)
	}
	if u.Scheme != "redis" && u.Scheme != "rediss" {
		return opt, fmt.Errorf("onbekend schema %q", u.Scheme)
	}
	opt.TLS = u.Scheme == "rediss"

	// host:port
	host := u.Host
	if host == "" {
		return opt, errors.New("host is missing")
	}
	if !strings.Contains(host, ":") {
		host += ":6379"
	}
	opt.Addr = host

	// password
	if u.User != nil {
		if pass, ok := u.User.Password(); ok {
			opt.Password = pass
		}
	}

	// db
	if u.Path != "" && u.Path != "/" {
		dbStr := strings.TrimPrefix(u.Path, "/")
		db, err := strconv.Atoi(dbStr)
		if err != nil || db < 0 {
			return opt, errors.New("ongeldig db-nummer")
		}
		opt.DB = db
	}

	return opt, nil
}

// encodeCommand codeert een commando als RESP-array van bulkstrings:
// encodeCommand("SET","k","v") == "*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$1\r\nv\r\n". Lengte in bytes.
func encodeCommand(args ...string) []byte {
	var buf bytes.Buffer
	// array header
	fmt.Fprintf(&buf, "*%d\r\n", len(args))
	for _, a := range args {
		// bulk string header: length in bytes
		fmt.Fprintf(&buf, "$%d\r\n", len([]byte(a)))
		buf.WriteString(a)
		buf.WriteString("\r\n")
	}
	return buf.Bytes()
}

// readReply leest één RESP2-antwoord: "+tekst" → string, ":n" → int64, "$n\r\ndata\r\n" → string,
// "$-1" en "*-1" → nil, "*n" → []any (elk element recursief), "-fout" → fout van type redisError.
// Een ongeldig voorvoegsel of lengte geeft een gewone fout.
func readReply(br *bufio.Reader) (any, error) {
	// Lees het eerste teken
	prefix, err := br.ReadByte()
	if err != nil {
		return nil, err
	}

	switch prefix {
	case '+': // bulk string
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return strings.TrimSuffix(line, "\r\n"), nil
	case '-': // error
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return nil, redisError(strings.TrimSuffix(line, "\r\n"))
	case ':': // integer
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		n, err := strconv.ParseInt(strings.TrimSuffix(line, "\r\n"), 10, 64)
		if err != nil {
			return nil, err
		}
		return n, nil
	case '$': // bulk string with length
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		lenStr := strings.TrimSuffix(line, "\r\n")
		l, err := strconv.Atoi(lenStr)
		if err != nil {
			return nil, err
		}
		if l == -1 {
			return nil, nil
		}
		// read l bytes + trailing CRLF
		data := make([]byte, l+2)
		if _, err := io.ReadFull(br, data); err != nil {
			return nil, err
		}
		return string(data[:l]), nil
	case '*': // array
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		lenStr := strings.TrimSuffix(line, "\r\n")
		l, err := strconv.Atoi(lenStr)
		if err != nil {
			return nil, err
		}
		if l == -1 {
			return nil, nil
		}
		res := make([]any, 0, l)
		for i := 0; i < l; i++ {
			elem, err := readReply(br)
			if err != nil {
				return nil, err
			}
			res = append(res, elem)
		}
		return res, nil
	default:
		return nil, fmt.Errorf("onbekend voorvoegsel %q", string(prefix))
	}
}

// RedisKV is de Redis-implementatie van KeyValueStore: één verbinding, serialisatie met een mutex,
// automatisch opnieuw verbinden na een netwerkfout.
type RedisKV struct {
	opts redisOpts
	mu   sync.Mutex
	conn net.Conn
	br   *bufio.Reader
}

// NewRedisKV verbindt met de URL (zie parseRedisURL) en controleert met PING dat Redis bereikbaar is.
func NewRedisKV(ctx context.Context, url string) (*RedisKV, error) {
	opts, err := parseRedisURL(url)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL ongeldig: %w", err)
	}
	r := &RedisKV{opts: opts}
	if err := r.Ping(ctx); err != nil {
		return nil, fmt.Errorf("redis op %s niet bereikbaar: %w", opts.Addr, err)
	}
	return r, nil
}

func (r *RedisKV) connect(ctx context.Context) error {
	d := net.Dialer{Timeout: 5 * time.Second}
	c, err := d.DialContext(ctx, "tcp", r.opts.Addr)
	if err != nil {
		return err
	}
	if r.opts.TLS {
		host, _, _ := net.SplitHostPort(r.opts.Addr)
		c = tls.Client(c, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	}
	r.conn, r.br = c, bufio.NewReader(c)
	if r.opts.Password != "" {
		if _, err := r.roundtrip(ctx, "AUTH", r.opts.Password); err != nil {
			r.drop()
			return err
		}
	}
	if r.opts.DB != 0 {
		if _, err := r.roundtrip(ctx, "SELECT", strconv.Itoa(r.opts.DB)); err != nil {
			r.drop()
			return err
		}
	}
	return nil
}

func (r *RedisKV) drop() {
	if r.conn != nil {
		_ = r.conn.Close()
	}
	r.conn, r.br = nil, nil
}

func (r *RedisKV) roundtrip(ctx context.Context, args ...string) (any, error) {
	dl := time.Now().Add(5 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(dl) {
		dl = d
	}
	_ = r.conn.SetDeadline(dl)
	if _, err := r.conn.Write(encodeCommand(args...)); err != nil {
		return nil, err
	}
	return readReply(r.br)
}

// do voert één commando uit; bij een netwerkfout wordt de verbinding gesloten (volgende aanroep verbindt opnieuw).
func (r *RedisKV) do(ctx context.Context, args ...string) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.conn == nil {
		if err := r.connect(ctx); err != nil {
			return nil, err
		}
	}
	v, err := r.roundtrip(ctx, args...)
	var re redisError
	if err != nil && !errors.As(err, &re) {
		r.drop()
	}
	return v, err
}

// mapErr zet Redis-foutantwoorden om naar de gedeelde fouten.
func mapErr(err error) error {
	var re redisError
	if errors.As(err, &re) {
		s := string(re)
		switch {
		case len(s) >= 9 && s[:9] == "WRONGTYPE":
			return ErrWrongType
		case s == "ERR value is not an integer or out of range":
			return ErrNotInteger
		}
	}
	return err
}

func asInt(v any, err error) (int64, error) {
	if err != nil {
		return 0, mapErr(err)
	}
	n, ok := v.(int64)
	if !ok {
		return 0, fmt.Errorf("redis: onverwacht antwoord %T", v)
	}
	return n, nil
}

func asString(v any, err error) (string, error) {
	if err != nil {
		return "", mapErr(err)
	}
	if v == nil {
		return "", ErrKeyNotFound
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("redis: onverwacht antwoord %T", v)
	}
	return s, nil
}

func ms(d time.Duration) string { return strconv.FormatInt(d.Milliseconds(), 10) }

func (r *RedisKV) Get(ctx context.Context, key string) (string, error) {
	return asString(r.do(ctx, "GET", key))
}

func (r *RedisKV) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	args := []string{"SET", key, value}
	if ttl > 0 {
		args = append(args, "PX", ms(max(ttl, time.Millisecond)))
	}
	_, err := r.do(ctx, args...)
	return mapErr(err)
}

func (r *RedisKV) Delete(ctx context.Context, keys ...string) (int, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	n, err := asInt(r.do(ctx, append([]string{"DEL"}, keys...)...))
	return int(n), err
}

func (r *RedisKV) Incr(ctx context.Context, key string) (int64, error) {
	return asInt(r.do(ctx, "INCR", key))
}

func (r *RedisKV) Expire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	n, err := asInt(r.do(ctx, "PEXPIRE", key, ms(ttl)))
	return n == 1, err
}

func (r *RedisKV) LPush(ctx context.Context, key string, values ...string) (int64, error) {
	return asInt(r.do(ctx, append([]string{"LPUSH", key}, values...)...))
}

func (r *RedisKV) RPush(ctx context.Context, key string, values ...string) (int64, error) {
	return asInt(r.do(ctx, append([]string{"RPUSH", key}, values...)...))
}

func (r *RedisKV) LPop(ctx context.Context, key string) (string, error) {
	return asString(r.do(ctx, "LPOP", key))
}

func (r *RedisKV) RPop(ctx context.Context, key string) (string, error) {
	return asString(r.do(ctx, "RPOP", key))
}

func (r *RedisKV) LRange(ctx context.Context, key string, start, stop int) ([]string, error) {
	v, err := r.do(ctx, "LRANGE", key, strconv.Itoa(start), strconv.Itoa(stop))
	if err != nil {
		return nil, mapErr(err)
	}
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, it := range items {
		s, _ := it.(string)
		out = append(out, s)
	}
	return out, nil
}

func (r *RedisKV) LLen(ctx context.Context, key string) (int64, error) {
	return asInt(r.do(ctx, "LLEN", key))
}

func (r *RedisKV) Ping(ctx context.Context) error {
	_, err := r.do(ctx, "PING")
	return err
}

func (r *RedisKV) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.drop()
	return nil
}
