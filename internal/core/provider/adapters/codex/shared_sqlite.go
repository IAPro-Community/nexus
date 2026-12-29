package codex

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type sqlQueryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// checkpointSQLite applies a profile's WAL to its primary database before it
// is merged or archived. It uses a non-immutable connection because the WAL
// must be visible and folded in; closing the connection flushes it.
func checkpointSQLite(path string) error {
	db, err := sql.Open("sqlite", sqliteURI(path, "mode=rw&_pragma=busy_timeout(5000)"))
	if err != nil {
		return err
	}
	ctx := context.Background()
	_, execErr := db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return errors.Join(execErr, db.Close())
}

// mergeSQLiteDatabase copies every table from own into main without dropping
// rows. Tables present only in own are created first; missing columns are
// added. Existing rows keep the host version unless own has a clearly newer
// timestamp. Foreign keys are disabled for the bulk copy and the whole table
// copy happens in one transaction so a failure leaves main unchanged.
func mergeSQLiteDatabase(own, main string) (err error) {
	if _, statErr := os.Stat(main); os.IsNotExist(statErr) {
		if err := os.MkdirAll(filepath.Dir(main), 0700); err != nil {
			return err
		}
		f, createErr := os.OpenFile(main, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if createErr != nil && !os.IsExist(createErr) {
			return createErr
		}
		if f != nil {
			_ = f.Close()
		}
	}
	db, err := sql.Open("sqlite", sqliteURI(main, "mode=rw&_pragma=busy_timeout(5000)"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()

	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS own`, sqliteURI(own, "mode=ro")); err != nil {
		return err
	}
	detached := false
	defer func() {
		if !detached {
			_, _ = conn.ExecContext(ctx, `DETACH DATABASE own`)
		}
	}()
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	tables, err := queryStringsQ(ctx, tx, `SELECT name FROM own.sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return err
	}
	skip := map[string]bool{}
	turnMetadata := isTurnMetadataDB(ctx, tx)
	for _, table := range tables {
		if skip[table] {
			continue
		}
		if turnMetadata && table == "facts" {
			// facts reference turns(id); mergeTurnsAndFacts copies both together
			// after assigning each own turn its main id.
			continue
		}
		if turnMetadata && table == "turns" {
			if err := mergeTurnsAndFacts(ctx, tx); err != nil {
				return fmt.Errorf("turn metadata: %w", err)
			}
			skip["facts"] = true
			continue
		}
		if err := mergeSQLiteTable(ctx, tx, table); err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
	}
	extras, _ := sqliteSchemaExtras(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true

	_, detachErr := conn.ExecContext(ctx, `DETACH DATABASE own`)
	detached = true
	for _, stmt := range extras {
		// Schema extras are best-effort: an older trigger/index must not undo
		// or block the data copy, which already committed.
		_, _ = conn.ExecContext(ctx, stmt)
	}
	_, checkpointErr := conn.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return errors.Join(detachErr, checkpointErr)
}

// mergeSQLiteIntoStore brings a profile-local SQLite database into the host
// database without dropping rows. The caller then moves the profile's file to
// a backup and links the host database in its place.
func mergeSQLiteIntoStore(home, store, name string) (bool, error) {
	local := filepath.Join(home, name)
	target := filepath.Join(store, name)
	if isLinkTo(local, target) {
		return false, nil
	}
	info, err := os.Stat(local)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, nil
	}
	if targetInfo, statErr := os.Stat(target); statErr == nil && os.SameFile(info, targetInfo) {
		return false, nil
	}
	// Checkpoint profile-local WAL first so the merged backup sees live rows.
	if err := checkpointSQLite(local); err != nil {
		return false, err
	}
	if err := os.MkdirAll(store, 0700); err != nil {
		return false, err
	}
	if err := mergeSQLiteDatabase(local, target); err != nil {
		return false, err
	}
	return true, nil
}

func mergeSQLiteTable(ctx context.Context, q sqlQueryer, table string) error {
	quoted := quoteSQLiteIdent(table)
	if err := ensureSQLiteTable(ctx, q, table); err != nil {
		return err
	}
	if err := ensureSQLiteColumns(ctx, q, table); err != nil {
		return err
	}
	ownCols, err := sqliteColumnNames(ctx, q, table, "own")
	if err != nil {
		return err
	}
	mainCols, err := sqliteColumnNames(ctx, q, table, "main")
	if err != nil {
		return err
	}
	mainSet := make(map[string]struct{}, len(mainCols))
	for _, name := range mainCols {
		mainSet[name] = struct{}{}
	}
	common := make([]string, 0, len(ownCols))
	for _, name := range ownCols {
		if _, ok := mainSet[name]; ok {
			common = append(common, name)
		}
	}
	if len(common) == 0 {
		return nil
	}

	autoPK, _, err := sqliteAutoIncrementPK(ctx, q, table)
	if err != nil {
		return err
	}
	insertNames := make([]string, 0, len(common))
	for _, name := range common {
		if name == autoPK {
			continue
		}
		insertNames = append(insertNames, name)
	}
	if len(insertNames) == 0 {
		return nil
	}
	quotedInsert := quoteSQLiteIdents(insertNames)
	// #nosec G202 -- identifiers are read from the two SQLite schemas.
	insert := `INSERT OR IGNORE INTO main.` + quoted + ` (` + quotedInsert + `)
		SELECT ` + quotedInsert + ` FROM own.` + quoted
	if _, err := q.ExecContext(ctx, insert); err != nil {
		return err
	}
	// Reconcile rows now present on both sides. AUTOINCREMENT ids are local
	// handles and must never be compared across databases.
	if autoPK != "" {
		return nil
	}
	newer := sqliteNewerExpression(table, common)
	if newer == "" {
		return nil
	}
	uniqueCols, err := sqliteUniqueColumns(ctx, q, table)
	if err != nil {
		return err
	}
	if len(uniqueCols) == 0 {
		return nil
	}
	uniqueSet := make(map[string]struct{}, len(uniqueCols))
	for _, name := range uniqueCols {
		uniqueSet[name] = struct{}{}
	}
	for _, name := range uniqueCols {
		if _, ok := mainSet[name]; !ok {
			return nil
		}
	}
	var matchedCols, setCols []string
	for _, name := range common {
		if name == autoPK {
			continue
		}
		col := quoteSQLiteIdent(name)
		if _, isUnique := uniqueSet[name]; isUnique {
			matchedCols = append(matchedCols, `main.`+quoted+`.`+col+` = own.`+quoted+`.`+col)
			continue
		}
		setCols = append(setCols, col+` = own.`+quoted+`.`+col)
	}
	if len(setCols) == 0 || len(matchedCols) == 0 {
		return nil
	}
	// #nosec G202 -- identifiers come from the database schemas.
	query := `UPDATE main.` + quoted + ` SET ` + strings.Join(setCols, ", ") + `
		FROM own.` + quoted + ` WHERE ` + strings.Join(matchedCols, " AND ") + ` AND ` + newer
	_, err = q.ExecContext(ctx, query)
	return err
}

func ensureSQLiteTable(ctx context.Context, q sqlQueryer, table string) error {
	var createSQL sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT sql FROM own.sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&createSQL); err != nil {
		return err
	}
	if !createSQL.Valid || strings.TrimSpace(createSQL.String) == "" {
		return nil
	}
	exists, err := hasTableQ(ctx, q, "main", table)
	if err != nil || exists {
		return err
	}
	create := qualifyCreateTableSQL(createSQL.String)
	// #nosec G202 -- statement comes from the trusted SQLite schema.
	_, err = q.ExecContext(ctx, create)
	return err
}

func qualifyCreateTableSQL(statement string) string {
	lower := strings.ToLower(statement)
	idx := strings.Index(lower, "create")
	if idx < 0 {
		return statement
	}
	pos := idx + len("create")
	for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
		pos++
	}
	if len(lower) >= pos+len("temp") && lower[pos:pos+len("temp")] == "temp" {
		pos += len("temp")
		for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
			pos++
		}
	}
	if !strings.HasPrefix(lower[pos:], "table") {
		return statement
	}
	pos += len("table")
	for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
		pos++
	}
	if strings.HasPrefix(lower[pos:], "if") {
		pos += len("if")
		for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
			pos++
		}
		if strings.HasPrefix(lower[pos:], "not") {
			pos += len("not")
			for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
				pos++
			}
		}
		if strings.HasPrefix(lower[pos:], "exists") {
			pos += len("exists")
			for pos < len(statement) && (statement[pos] == ' ' || statement[pos] == '\t' || statement[pos] == '\n' || statement[pos] == '\r') {
				pos++
			}
		}
	}
	return statement[:pos] + "main." + statement[pos:]
}

// ensureSQLiteColumns adds columns that exist in own but not in main. Without
// this a database written by a newer Codex version would silently lose those
// fields when the store was created by an older profile.
func ensureSQLiteColumns(ctx context.Context, q sqlQueryer, table string) error {
	mainCols, err := sqliteColumnNames(ctx, q, table, "main")
	if err != nil {
		return err
	}
	mainSet := make(map[string]struct{}, len(mainCols))
	for _, name := range mainCols {
		mainSet[name] = struct{}{}
	}
	info, err := sqliteTableInfo(ctx, q, table, "own")
	if err != nil {
		return err
	}
	quoted := quoteSQLiteIdent(table)
	for _, col := range info {
		if _, ok := mainSet[col.name]; ok {
			continue
		}
		decl := col.typ
		if strings.TrimSpace(decl) == "" {
			decl = "TEXT"
		}
		// #nosec G202 -- table/column/type come from the database schema.
		stmt := `ALTER TABLE main.` + quoted + ` ADD COLUMN ` + quoteSQLiteIdent(col.name) + ` ` + decl
		if _, err := q.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

type sqliteColumn struct {
	name string
	typ  string
}

func sqliteTableInfo(ctx context.Context, q sqlQueryer, table, schema string) ([]sqliteColumn, error) {
	// #nosec G201 -- schema is main or own and table is quoted as a literal.
	rows, err := q.QueryContext(ctx, `SELECT name, type FROM pragma_table_info(`+sqliteLiteral(table)+`,`+sqliteLiteral(schema)+`)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var cols []sqliteColumn
	for rows.Next() {
		var col sqliteColumn
		if err := rows.Scan(&col.name, &col.typ); err != nil {
			return nil, err
		}
		cols = append(cols, col)
	}
	return cols, rows.Err()
}

func sqliteColumnNames(ctx context.Context, q sqlQueryer, table, schema string) ([]string, error) {
	cols, err := sqliteTableInfo(ctx, q, table, schema)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(cols))
	for i, col := range cols {
		names[i] = col.name
	}
	return names, nil
}

func sqliteAutoIncrementPK(ctx context.Context, q sqlQueryer, table string) (string, bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT name, type FROM pragma_table_info(`+sqliteLiteral(table)+`,'own') WHERE pk > 0`)
	if err != nil {
		return "", false, err
	}
	defer func() { _ = rows.Close() }()
	var pks []sqliteColumn
	for rows.Next() {
		var col sqliteColumn
		if err := rows.Scan(&col.name, &col.typ); err != nil {
			return "", false, err
		}
		pks = append(pks, col)
	}
	if err := rows.Err(); err != nil {
		return "", false, err
	}
	if len(pks) != 1 {
		return "", false, nil
	}
	if strings.EqualFold(strings.TrimSpace(pks[0].typ), "INTEGER") {
		return pks[0].name, true, nil
	}
	return "", false, nil
}

func sqliteUniqueColumns(ctx context.Context, q sqlQueryer, table string) ([]string, error) {
	// A UNIQUE constraint is the natural identity across databases. A plain
	// primary key may be an auto-numbered local rowid (turns.id, logs.id); only
	// accept it when it cannot collide between accounts.
	indexes, err := queryStringsQ(ctx, q, `SELECT name FROM pragma_index_list(`+sqliteLiteral(table)+`,'own') WHERE "unique" = 1 AND origin IN ('u','pk')`)
	if err != nil {
		return nil, err
	}
	for _, index := range indexes {
		cols, err := queryStringsQ(ctx, q, `SELECT name FROM pragma_index_info(`+sqliteLiteral(index)+`,'own')`)
		if err != nil {
			return nil, err
		}
		if len(cols) == 0 {
			continue
		}
		// Skip integer primary keys: SQLite assigns overlapping ids in two
		// independent databases of the same application.
		if len(cols) == 1 {
			info, err := sqliteTableInfo(ctx, q, table, "own")
			if err == nil {
				for _, col := range info {
					if col.name == cols[0] && strings.Contains(strings.ToUpper(col.typ), "INT") {
						goto nextIndex
					}
				}
			}
		}
		return cols, nil
	nextIndex:
	}
	return nil, nil
}

// sqliteNewerExpression returns a condition expressing that own's row is
// newer than main's. It is deliberately conservative: when no reliable
// timestamp column exists, the host row wins.
func sqliteNewerExpression(table string, sharedCols []string) string {
	quoted := quoteSQLiteIdent(table)
	has := make(map[string]struct{}, len(sharedCols))
	for _, col := range sharedCols {
		has[col] = struct{}{}
	}
	for _, candidate := range []string{
		"updated_at_ms", "updated_at", "updated_at_ordinal", "source_updated_at",
		"created_at_ms", "created_at", "generated_at", "completed_at_ms",
		"last_success_at", "completed_at",
	} {
		if _, ok := has[candidate]; !ok {
			continue
		}
		col := quoteSQLiteIdent(candidate)
		return `own.` + quoted + `.` + col + ` > main.` + quoted + `.` + col
	}
	return ""
}

func isTurnMetadataDB(ctx context.Context, q sqlQueryer) bool {
	if !hasColumnQ(ctx, q, "own", "turns", "rollout") ||
		!hasColumnQ(ctx, q, "own", "turns", "turn_id") ||
		!hasColumnQ(ctx, q, "own", "facts", "turn") {
		return false
	}
	ok, err := hasTableQ(ctx, q, "own", "facts")
	return err == nil && ok
}

// mergeTurnsAndFacts copies turn metadata while renumbering turn ids. facts
// reference turns by their auto-assigned id, so copying that id verbatim
// would attach an account's facts to another account's turn.
func mergeTurnsAndFacts(ctx context.Context, q sqlQueryer) error {
	if err := ensureSQLiteTable(ctx, q, "turns"); err != nil {
		return err
	}
	if err := ensureSQLiteTable(ctx, q, "facts"); err != nil {
		return err
	}
	if err := ensureSQLiteColumns(ctx, q, "turns"); err != nil {
		return err
	}
	if err := ensureSQLiteColumns(ctx, q, "facts"); err != nil {
		return err
	}
	turnCols, err := sharedSQLiteColumns(ctx, q, "turns")
	if err != nil {
		return err
	}
	var insertCols []string
	for _, name := range turnCols {
		if name != "id" {
			insertCols = append(insertCols, name)
		}
	}
	if len(insertCols) == 0 {
		return nil
	}
	rolloutIdx, turnIdx := -1, -1
	for i, name := range insertCols {
		switch name {
		case "rollout":
			rolloutIdx = i
		case "turn_id":
			turnIdx = i
		}
	}
	quotedTurns := quoteSQLiteIdent("turns")
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(insertCols)), ", ")
	// #nosec G202 -- identifiers are read from the database schemas.
	insertTurn := `INSERT INTO main.` + quotedTurns + ` (` + quoteSQLiteIdents(insertCols) + `) VALUES (` + placeholders + `)`

	factCols, err := sharedSQLiteColumns(ctx, q, "facts")
	if err != nil {
		return err
	}
	factTarget := make([]string, 0, len(factCols))
	factSelect := make([]string, 0, len(factCols))
	factTurn := false
	for _, name := range factCols {
		factTarget = append(factTarget, quoteSQLiteIdent(name))
		if name == "turn" {
			factTurn = true
			factSelect = append(factSelect, "?")
			continue
		}
		factSelect = append(factSelect, quoteSQLiteIdent(name))
	}
	var insertFacts string
	if len(factCols) > 0 && factTurn {
		// #nosec G202 -- identifiers are read from the database schemas.
		insertFacts = `INSERT OR IGNORE INTO main.` + quoteSQLiteIdent("facts") + ` (` + strings.Join(factTarget, ", ") + `)
			SELECT ` + strings.Join(factSelect, ", ") + ` FROM own.` + quoteSQLiteIdent("facts") + ` WHERE ` + quoteSQLiteIdent("turn") + ` = ?`
	}

	if rolloutIdx < 0 || turnIdx < 0 {
		return mergeSQLiteTable(ctx, q, "turns")
	}
	// #nosec G202 -- identifiers are read from the database schemas.
	rows, err := q.QueryContext(ctx, `SELECT id, `+quoteSQLiteIdents(insertCols)+` FROM own.`+quotedTurns+` ORDER BY id`)
	if err != nil {
		return err
	}
	type ownTurn struct {
		id   int64
		vals []any
	}
	var turns []ownTurn
	for rows.Next() {
		var id int64
		vals := make([]any, len(insertCols))
		ptrs := make([]any, 0, len(insertCols)+1)
		ptrs = append(ptrs, &id)
		for i := range vals {
			ptrs = append(ptrs, &vals[i])
		}
		if err := rows.Scan(ptrs...); err != nil {
			_ = rows.Close()
			return err
		}
		turns = append(turns, ownTurn{id: id, vals: vals})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, turn := range turns {
		var targetID int64
		err := q.QueryRowContext(ctx, `SELECT id FROM main.`+quotedTurns+` WHERE `+quoteSQLiteIdent("rollout")+` = ? AND `+quoteSQLiteIdent("turn_id")+` = ?`,
			turn.vals[rolloutIdx], turn.vals[turnIdx]).Scan(&targetID)
		switch {
		case err == nil:
			// The host already has this turn (rollout + turn_id are unique);
			// keep its row and only add facts it is missing.
		case errors.Is(err, sql.ErrNoRows):
			result, insertErr := q.ExecContext(ctx, insertTurn, turn.vals...)
			if insertErr != nil {
				return insertErr
			}
			targetID, err = result.LastInsertId()
			if err != nil {
				return err
			}
		default:
			return err
		}
		if insertFacts == "" {
			continue
		}
		if _, err := q.ExecContext(ctx, insertFacts, targetID, turn.id); err != nil {
			return err
		}
	}
	return nil
}

func sharedSQLiteColumns(ctx context.Context, q sqlQueryer, table string) ([]string, error) {
	ownCols, err := sqliteColumnNames(ctx, q, table, "own")
	if err != nil {
		return nil, err
	}
	mainCols, err := sqliteColumnNames(ctx, q, table, "main")
	if err != nil {
		return nil, err
	}
	mainSet := make(map[string]struct{}, len(mainCols))
	for _, name := range mainCols {
		mainSet[name] = struct{}{}
	}
	var out []string
	for _, name := range ownCols {
		if _, ok := mainSet[name]; ok {
			out = append(out, name)
		}
	}
	return out, nil
}

func sqliteSchemaExtras(ctx context.Context, q sqlQueryer) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT name, sql FROM own.sqlite_master
		WHERE type IN ('index', 'trigger') AND name NOT LIKE 'sqlite_%' AND sql IS NOT NULL ORDER BY type, name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var extras []string
	for rows.Next() {
		var name, stmt string
		if err := rows.Scan(&name, &stmt); err != nil {
			return nil, err
		}
		var count int
		if err := q.QueryRowContext(ctx, `SELECT count(*) FROM main.sqlite_master WHERE name = ?`, name).Scan(&count); err != nil {
			return nil, err
		}
		if count == 0 {
			extras = append(extras, stmt)
		}
	}
	return extras, rows.Err()
}

func quoteSQLiteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quoteSQLiteIdents(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteSQLiteIdent(name)
	}
	return strings.Join(quoted, ", ")
}

func sqliteLiteral(value string) string {
	return `'` + strings.ReplaceAll(value, `'`, `''`) + `'`
}

func hasTableQ(ctx context.Context, q sqlQueryer, schema, table string) (bool, error) {
	var n int
	// #nosec G202 -- schema is always main or own.
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM `+schema+`.sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&n)
	return n > 0, err
}

func hasColumnQ(ctx context.Context, q sqlQueryer, schema, table, column string) bool {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM pragma_table_info(`+sqliteLiteral(table)+`,`+sqliteLiteral(schema)+`) WHERE name = ?`, column).Scan(&n)
	return err == nil && n > 0
}

func queryStringsQ(ctx context.Context, q sqlQueryer, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

// mergeHistoryIntoStore copies the lines of a profile history.jsonl into the
// store's history without duplicating exact records. When every line carries
// a numeric ts, merged lines are ordered chronologically.
func mergeHistoryIntoStore(home, store string) error {
	local := filepath.Join(home, "history.jsonl")
	target := filepath.Join(store, "history.jsonl")
	if isLinkTo(local, target) {
		return nil
	}
	localLines, err := readLines(local)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(localLines) == 0 {
		return nil
	}
	existing, err := readLines(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	seen := make(map[string]struct{}, len(existing)+len(localLines))
	var merged []string
	for _, line := range existing {
		if strings.TrimSpace(line) == "" {
			continue
		}
		seen[line] = struct{}{}
		merged = append(merged, line)
	}
	for _, line := range localLines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		merged = append(merged, line)
	}
	if len(merged) == 0 {
		return nil
	}
	sortHistoryLines(merged)
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(strings.Join(merged, "\n")+"\n"), 0600)
}

type historyLine struct {
	body string
	ts   int64
	ok   bool
	seq  int
}

func sortHistoryLines(lines []string) {
	parsed := make([]historyLine, len(lines))
	allTimed := true
	for i, line := range lines {
		parsed[i] = historyLine{body: line, seq: i}
		var envelope struct {
			TS json.Number `json:"ts"`
		}
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		if err := dec.Decode(&envelope); err == nil {
			if ts, err := envelope.TS.Int64(); err == nil {
				parsed[i].ts, parsed[i].ok = ts, true
			}
		}
		if !parsed[i].ok {
			allTimed = false
		}
	}
	if !allTimed {
		return
	}
	sort.SliceStable(parsed, func(i, j int) bool {
		if parsed[i].ts == parsed[j].ts {
			return parsed[i].seq < parsed[j].seq
		}
		return parsed[i].ts < parsed[j].ts
	})
	for i := range parsed {
		lines[i] = parsed[i].body
	}
}

func readLines(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n"), nil
}
