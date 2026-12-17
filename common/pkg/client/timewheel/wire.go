package timewheel

import "github.com/google/wire"

var ProviderSet = wire.NewSet(NewTimeWheel)
