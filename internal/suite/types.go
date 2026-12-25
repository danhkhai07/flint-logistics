package suite

import (
	"slices"

	"flintsoftware.vn/flint-logistics/internal/access"
	"flintsoftware.vn/flint-logistics/internal/platform/config"
	"flintsoftware.vn/flint-logistics/internal/platform/router"
	"flintsoftware.vn/flint-logistics/internal/transport"
)

// Types are the structs of the API that the web app gets as TypeScript, Unions the texts with a fixed set of values.
var Types = slices.Concat([]any{config.App{}, router.IDReply{}, router.DoneReply{}, router.ErrorReply{}},
	access.Types, transport.Types)
var Unions = slices.Concat([]any{config.AuthModes}, transport.Unions)
