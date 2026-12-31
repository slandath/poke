package prep

import "app/resources"

// Builtin is the checked-in prep data, parsed once at startup: a parse error
// panics, so it fails startup and the tests, never a request (spec 12,
// detail 17).
var Builtin = MustLoad(resources.Prep)
