// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package platform

// Het contract dat de generator van platform verwacht. Dit bestand compileert alleen als het platform deze typen en
// functies levert; zo blijkt een afwijking al bij het ontwerp van het platform, niet pas bij de eerste feature.

import (
	"context"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
)

func generatorContract() {
	var d Deps
	var _ *sqlx.DB = d.DB
	var _ func() time.Time = d.Now
	var _ *Broker = d.Events
	var _ *Broker = NewBroker(16)
	var _ func(http.HandlerFunc, ...string) http.Handler = d.Auth.Protect
	var p Principal
	var _, _ string = p.Username, p.Role
	var _ func(context.Context) (Principal, bool) = PrincipalFrom
	var _ func(context.Context, Principal) context.Context = WithPrincipal
	var _ func(*http.Request, string) (int64, bool) = PathInt64
	var _ func(http.ResponseWriter, *http.Request, any) bool = ReadJSON
	var _ func(http.ResponseWriter, int, any) = WriteJSON
	var _ func(http.ResponseWriter, int, string) = WriteError
}
