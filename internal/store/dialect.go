package store

import "database/sql"

// dialect reúne lo que cambia de un motor de base de datos a otro. Las consultas
// son las mismas: escritas una vez y válidas en todos.
type dialect interface {
	// bind adapta los parámetros "?" de una consulta.
	bind(query string) string
	// lock hace que las transacciones que escriben vayan de una en una: las reglas
	// (prefijos sin solaparse, siempre un admin) leen antes de escribir.
	lock(txn) error
	// snapshot son las opciones para leer todo tal como está en un instante.
	snapshot() *sql.TxOptions
	// version lee cuántas migraciones se han aplicado y setVersion lo guarda.
	version(txn) (int, error)
	setVersion(txn, int) error
	migrations() []string
	// resync sigue la numeración después de copiar filas con su id.
	resync(tx txn, table string) error
	// rule traduce los errores del motor a errores del dominio.
	rule(error) error
}
