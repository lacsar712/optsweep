package opts

type Options struct{ Limit int }

// LimitOr returns o.Limit or def when unset.
// A nil o is treated as unset, so callers may safely pass nil to get def.
func LimitOr(o *Options, def int) int {
	if o == nil || o.Limit == 0 {
		return def
	}
	return o.Limit
}
