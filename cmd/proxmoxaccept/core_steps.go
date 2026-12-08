package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HostOnline controleert dat de host de status "online" heeft.
func (s Session) HostOnline(ctx context.Context, id int64) error {
	body, err := s.call(ctx, http.MethodGet, fmt.Sprintf("/api/v1/hosts/%d", id), nil)
	if err != nil {
		return err
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return fmt.Errorf("onleesbaar antwoord: %v", err)
	}
	if !strings.EqualFold(out.Status, "online") {
		return fmt.Errorf("host niet online (status %q)", out.Status)
	}
	return nil
}

// Permissions controleert de rechten van de host (status 200).
func (s Session) Permissions(ctx context.Context, id int64) error {
	_, err := s.call(ctx, http.MethodGet, fmt.Sprintf("/api/v1/hosts/%d/permissions", id), nil)
	return err
}

// RemoveHostsNamed verwijdert alleen hosts met exact deze naam.
func (s Session) RemoveHostsNamed(ctx context.Context, name string) error {
	rows, err := s.listHosts(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, h := range rows {
		if h.Naam != name {
			continue
		}
		if _, err := s.call(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/hosts/%d", h.ID), nil); err != nil {
			errs = append(errs, fmt.Errorf("host %d: %w", h.ID, err))
		}
	}
	return errors.Join(errs...)
}

// StartInstall start de database-installatie (status 202).
func (s Session) StartInstall(ctx context.Context, hostID int64) (opID string, clusterID int64, err error) {
	in := map[string]any{
		"host": hostID, "naam": ClusterName, "nodes": 1,
		"idempotency_key": "dt-accept-" + s.Deps.RunID,
	}
	code, body, err := doJSON(ctx, s.Deps, s.Token, http.MethodPost, "/api/v1/databases/clusters", in)
	if err != nil {
		return "", 0, err
	}
	if code != http.StatusAccepted {
		return "", 0, fmt.Errorf("status %d: %s", code, strings.TrimSpace(string(body)))
	}
	var out struct {
		ID        string `json:"id"`
		ClusterID int64  `json:"cluster_id"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", 0, fmt.Errorf("onleesbaar antwoord: %v", err)
	}
	if out.ID == "" {
		return "", 0, errors.New("antwoord bevat geen operatie-id")
	}
	return out.ID, out.ClusterID, nil
}

// WaitOperation pollt de operatie tot hij klaar is, mislukt of de tijd om is.
func (s Session) WaitOperation(ctx context.Context, opID string) error {
	wctx, cancel := context.WithTimeout(ctx, s.Deps.MaxWait)
	defer cancel()
	for {
		if err := wctx.Err(); err != nil {
			return s.waitEnd(ctx)
		}
		body, err := s.call(wctx, http.MethodGet, "/api/v1/operations/"+opID, nil)
		if err != nil && strings.HasPrefix(err.Error(), "status 404") {
			return err
		}
		if err == nil {
			var op OpState
			if json.Unmarshal(body, &op) == nil {
				if done, verr := OperationVerdict(op); done {
					return verr
				}
			}
		}
		select {
		case <-wctx.Done():
			return s.waitEnd(ctx)
		case <-time.After(s.Deps.Poll):
		}
	}
}

func (s Session) waitEnd(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("time-out na %s", s.Deps.MaxWait)
}

// RemoveAcceptClusters verwijdert alleen clusters met een dt-accept--naam.
func (s Session) RemoveAcceptClusters(ctx context.Context, opID string) error {
	body, err := s.call(ctx, http.MethodGet, "/api/v1/databases/clusters", nil)
	if err != nil {
		return err
	}
	var list struct {
		Items []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return fmt.Errorf("onleesbare clusterlijst: %v", err)
	}
	var errs []error
	for _, c := range list.Items {
		if !IsAcceptName(c.Name) {
			continue
		}
		path := fmt.Sprintf("/api/v1/databases/clusters/%d", c.ID)
		_, err := s.call(ctx, http.MethodDelete, path, nil)
		if err != nil && opID != "" {
			_, _ = s.call(ctx, http.MethodPost, "/api/v1/databases/operations/"+opID+"/cleanup", nil)
			_, err = s.call(ctx, http.MethodDelete, path, nil)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("cluster %d: %w", c.ID, err))
		}
	}
	return errors.Join(errs...)
}
