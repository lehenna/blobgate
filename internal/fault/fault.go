// Package fault defines the errors that the person can fix.
package fault

// Rule is a broken rule. Its text is safe to show as is, so adding a new one
// does not force touching whoever translates errors.
type Rule string

func (r Rule) Error() string { return string(r) }
