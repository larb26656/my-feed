package domain

import "github.com/larb26656/my-feed/backend/internal/platform/apperr"

// ErrManualSourceImmutable identifies an operation that cannot change a manual Source.
var ErrManualSourceImmutable = apperr.Definition{Kind: apperr.KindConflict, Code: "MANUAL_SOURCE_IMMUTABLE"}

// ErrPushSourceImmutable identifies an operation that cannot change a Push Source.
var ErrPushSourceImmutable = apperr.Definition{Kind: apperr.KindConflict, Code: "PUSH_SOURCE_IMMUTABLE"}

// ErrSourceDeactivated identifies an operation that requires an active Source.
var ErrSourceDeactivated = apperr.Definition{Kind: apperr.KindConflict, Code: "SOURCE_DEACTIVATED"}
