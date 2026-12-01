package go_ora

import (
	"errors"
	"io"

	"github.com/sijms/go-ora/v2/network"
)

// Raw column mode (connection option RAW_COLUMNS=TRUE) keeps the values of a
// query whose columns all have simple types as their wire bytes, appended to
// one buffer per fetch, instead of decoding each into a boxed driver.Value.
// Callers read them with DataSet.NextRaw. Statements with other column types
// are decoded as usual.

var (
	ErrRawColumnsUnavailable = errors.New("raw columns are not available for this result set")
	// ErrRawColumnsActive is returned by Next for a result set holding raw
	// values, which only NextRaw can read.
	ErrRawColumnsActive = errors.New("result set holds raw column values; read it with DataSet.NextRaw")
)

type rawRows struct {
	active bool
	arena  []byte
	cells  [][]byte
	last   [][]byte
	rows   int
	next   int
}

func rawColumnSupported(col *ParameterInfo) bool {
	switch col.DataType {
	case NCHAR, CHAR:
		// only database-charset UTF-8 text is passed through
		return col.CharsetForm != 2 && (col.CharsetID == 871 || col.CharsetID == 873)
	case NUMBER, IBFloat, IBDouble, RAW, DATE, TIMESTAMP, TIMESTAMPTZ, TimeStampDTY, TimeStampTZ_DTY:
		return true
	default:
		return false
	}
}

func (stmt *defaultStmt) useRawColumns() bool {
	if !stmt.rawChecked {
		stmt.rawChecked = true
		stmt.rawColumns = stmt.connection.connOption.RawColumns && stmt.stmtType == SELECT && len(stmt.columns) > 0
		for i := range stmt.columns {
			if !rawColumnSupported(&stmt.columns[i]) {
				stmt.rawColumns = false
			}
		}
	}
	return stmt.rawColumns
}

func (resultSet *ResultSet) readRawRow(session *network.Session, columns []ParameterInfo) error {
	raw := &resultSet.raw
	raw.active = true
	if len(raw.last) != len(columns) {
		raw.last = make([][]byte, len(columns))
	}
	for i := range columns {
		col := &columns[i]
		if col.getDataFromServer {
			if (col.DataType == NCHAR || col.DataType == CHAR) && col.MaxCharLen == 0 ||
				col.DataType == RAW && col.MaxLen == 0 {
				raw.last[i] = nil
			} else {
				start := len(raw.arena)
				var null bool
				var err error
				raw.arena, null, err = session.AppendClr(raw.arena)
				if err != nil {
					return err
				}
				if null {
					raw.last[i] = nil
				} else {
					raw.last[i] = raw.arena[start:len(raw.arena):len(raw.arena)]
				}
			}
		}
		raw.cells = append(raw.cells, raw.last[i])
	}
	raw.rows++
	return nil
}

// RawMode reports whether this result set holds raw column values.
func (dataSet *DataSet) RawMode() bool {
	rs := dataSet.currentResultSet()
	if rs.raw.active {
		return true
	}
	if stmt, ok := rs.parent.(*defaultStmt); ok {
		return stmt.useRawColumns()
	}
	return false
}

// RawColumnTypes returns the wire type of each column.
func (dataSet *DataSet) RawColumnTypes() []TNSType {
	rs := dataSet.currentResultSet()
	if rs.cols == nil {
		return nil
	}
	types := make([]TNSType, len(*rs.cols))
	for i, col := range *rs.cols {
		types[i] = col.DataType
	}
	return types
}

// NextRaw fills dest with the next row's raw values (nil for NULL). Values
// stay valid until the following call that fetches more rows.
func (dataSet *DataSet) NextRaw(dest [][]byte) error {
	rs := dataSet.currentResultSet()
	if !dataSet.RawMode() {
		return ErrRawColumnsUnavailable
	}
	raw := &rs.raw
	if raw.next >= raw.rows {
		if !rs.parent.hasMoreRows() {
			return io.EOF
		}
		capacity := len(raw.arena)
		raw.arena = make([]byte, 0, capacity)
		raw.cells = raw.cells[:0:0]
		raw.rows, raw.next = 0, 0
		if err := rs.parent.fetch(rs); err != nil {
			return err
		}
		if raw.rows == 0 {
			return io.EOF
		}
	}
	cols := len(raw.last)
	copy(dest, raw.cells[raw.next*cols:(raw.next+1)*cols])
	raw.next++
	return nil
}
