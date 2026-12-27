// Package fault define los errores que la persona puede corregir.
package fault

// Rule es una regla incumplida. Su texto es seguro para mostrarlo tal cual, así
// que añadir una nueva no obliga a tocar quien traduce los errores.
type Rule string

func (r Rule) Error() string { return string(r) }
