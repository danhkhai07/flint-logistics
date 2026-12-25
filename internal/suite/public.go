package suite

import (
	"context"
	"net/http"
	"strings"
	"time"

	"flintsoftware.vn/flint-logistics/internal/kernel"
	"flintsoftware.vn/flint-logistics/internal/platform/limit"
	"flintsoftware.vn/flint-logistics/internal/platform/router"
	"flintsoftware.vn/flint-logistics/internal/platform/web"
	"flintsoftware.vn/flint-logistics/internal/transport"
)

// public is what customers of the client see without an account: where the goods of their link are. It has a router of
// its own, so nothing else can be reached through it by mistake.
type public struct {
	router router.Router
	reads  limit.Limit
}

func (s *Suite) openToCustomers() *public {
	p := &public{reads: limit.Limit{Most: 90, Every: time.Minute}}
	transport.PublicRoutes(&p.router, s.Transport)
	return p
}

// Knock is Public for the web server, which asks it before anybody has signed in.
func (s *Suite) Knock(v *web.Visit) (router.Response, bool) {
	return s.Public(v.R.Context(), v.Request)
}

// Public answers a customer who has no account. ok is false for every other request, which has to come from somebody
// who has signed in.
func (s *Suite) Public(ctx context.Context, req *router.Request) (res router.Response, ok bool) {
	if req.Method != http.MethodGet || req.Path != "/api/places" && !strings.HasPrefix(req.Path, "/api/track/") {
		return res, false
	}
	if req.Address != "" && s.public.reads.Over(req.Address) { // the browser demo has no address
		return router.Failure(req, kernel.Refuse(kernel.KindTooMany, "Mở quá nhiều lần. Vui lòng thử lại sau ít phút.")), true
	}
	err := s.DB.Read(ctx, func(ctx context.Context) (err error) {
		res, err = s.public.router.Do(ctx, req)
		return err
	})
	if err != nil {
		return router.Failure(req, err), true
	}
	return res, true
}
