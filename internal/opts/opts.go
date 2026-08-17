package opts

type Options struct{ Limit int }

// LimitOr returns o.Limit or def when unset.
func LimitOr(o *Options, def int) int {
	if o.Limit == 0 {
		return def
	}
	return o.Limit
}
