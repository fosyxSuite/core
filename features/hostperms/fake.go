package hostperms

import (
	"context"
	"sync"
)

// FakePerms is de nep-PermSource: elke Inspect geeft de volgende Infos[i] (de laatste blijft herhaald).
type FakePerms struct {
	mu    sync.Mutex
	Infos []PermInfo
	Err   error
	Calls int
}

// Inspect geeft Err of de volgende info.
func (f *FakePerms) Inspect(_ context.Context, _ ConnLike) (PermInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := f.Calls
	f.Calls++
	if f.Err != nil {
		return PermInfo{}, f.Err
	}
	if len(f.Infos) == 0 {
		return PermInfo{}, nil
	}
	if i >= len(f.Infos) {
		i = len(f.Infos) - 1
	}
	return f.Infos[i], nil
}

// FakeSSH is de nep-SSHRunner: noteert doelen en commando's.
type FakeSSH struct {
	mu      sync.Mutex
	Err     error
	Targets []SSHTarget
	Cmds    []string
}

// Run noteert de aanroep en geeft Err.
func (f *FakeSSH) Run(_ context.Context, t SSHTarget, command string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Targets = append(f.Targets, t)
	f.Cmds = append(f.Cmds, command)
	return "", f.Err
}

var (
	_ PermSource = (*FakePerms)(nil)
	_ SSHRunner  = (*FakeSSH)(nil)
)
