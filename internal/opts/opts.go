package opts

type Options struct{ Limit int }

// LimitOr returns o.Limit or def when o is nil or unset.
func LimitOr(o *Options, def int) int {
	if o == nil || o.Limit == 0 {
		return def
	}
	return o.Limit
}
