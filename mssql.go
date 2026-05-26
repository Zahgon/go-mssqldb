package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net"
	"reflect"
	"time"

	"github.com/denisenkom/go-mssqldb/msdsn"
	"github.com/golang-sql/sqlexp"
)

// ReturnStatus may be used to return the return value from a proc.
//
//	var rs mssql.ReturnStatus
//	_, err := db.Exec("theproc", &rs)
//	log.Printf("return status = %d", rs)
type ReturnStatus int32

var driverInstance = &Driver{processQueryText: true}
var driverInstanceNoProcess = &Driver{processQueryText: false}

func init() {
	sql.Register("mssql", driverInstance)
	sql.Register("sqlserver", driverInstanceNoProcess)
	createDialer = func(p *msdsn.Config) Dialer {
		ka := p.KeepAlive
		if ka == 0 {
			ka = 30 * time.Second
		}
		return netDialer{&net.Dialer{KeepAlive: ka}}
	}
}

var createDialer func(p *msdsn.Config) Dialer

type netDialer struct {
	nd *net.Dialer
}

func (d netDialer) DialContext(ctx context.Context, network string, addr string) (net.Conn, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}

type Driver struct {
	logger optionalLogger

	processQueryText bool
}

// OpenConnector opens a new connector. Useful to dial with a context.
func (d *Driver) OpenConnector(dsn string) (*Connector, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) Open(dsn string) (driver.Conn, error) {
	_ = "STUB: not implemented"
	return *new(driver.Conn), nil
}

// SetLogger sets a Logger for both driver instances ("mssql" and "sqlserver").
// Use this to have go-msqldb log additional information in a format it picks.
// You can set either a Logger or a ContextLogger, but not both. Calling SetLogger
// will overwrite any ContextLogger you set with SetContextLogger.
func SetLogger(logger Logger) { _ = "STUB: not implemented"; return }

// SetLogger sets a Logger for the driver instance on which you call it.
// Use this to have go-msqldb log additional information in a format it picks.
// You can set either a Logger or a ContextLogger, but not both. Calling SetLogger
// will overwrite any ContextLogger you set with SetContextLogger.
func (d *Driver) SetLogger(logger Logger) { _ = "STUB: not implemented"; return }

// SetContextLogger sets a ContextLogger for both driver instances ("mssql" and "sqlserver").
// Use this to get callbacks from go-mssqldb with additional information and extra details
// that you can log in the format of your choice.
// You can set either a ContextLogger or a Logger, but not both. Calling SetContextLogger
// will overwrite any Logger you set with SetLogger.
func SetContextLogger(ctxLogger ContextLogger) { _ = "STUB: not implemented"; return }

// SetContextLogger sets a ContextLogger for the driver instance on which you call it.
// Use this to get callbacks from go-mssqldb with additional information and extra details
// that you can log in the format of your choice.
// You can set either a ContextLogger or a Logger, but not both. Calling SetContextLogger
// will overwrite any Logger you set with SetLogger.
func (d *Driver) SetContextLogger(ctxLogger ContextLogger) { _ = "STUB: not implemented"; return }

// NewConnector creates a new connector from a DSN.
// The returned connector may be used with sql.OpenDB.
func NewConnector(dsn string) (*Connector, error) { _ = "STUB: not implemented"; return nil, nil }

// NewConnectorConfig creates a new Connector for a DSN Config struct.
// The returned connector may be used with sql.OpenDB.
func NewConnectorConfig(config msdsn.Config) *Connector { _ = "STUB: not implemented"; return nil }

// Connector holds the parsed DSN and is ready to make a new connection
// at any time.
//
// In the future, settings that cannot be passed through a string DSN
// may be set directly on the connector.
type Connector struct {
	params msdsn.Config
	driver *Driver

	fedAuthRequired     bool
	fedAuthLibrary      int
	fedAuthADALWorkflow byte

	// callback that can provide a security token during login
	securityTokenProvider func(ctx context.Context) (string, error)

	// callback that can provide a security token during ADAL login
	adalTokenProvider func(ctx context.Context, serverSPN, stsURL string) (string, error)

	// SessionInitSQL is executed after marking a given session to be reset.
	// When not present, the next query will still reset the session to the
	// database defaults.
	//
	// When present the connection will immediately mark the session to
	// be reset, then execute the SessionInitSQL text to setup the session
	// that may be different from the base database defaults.
	//
	// For Example, the application relies on the following defaults
	// but is not allowed to set them at the database system level.
	//
	//    SET XACT_ABORT ON;
	//    SET TEXTSIZE -1;
	//    SET ANSI_NULLS ON;
	//    SET LOCK_TIMEOUT 10000;
	//
	// SessionInitSQL should not attempt to manually call sp_reset_connection.
	// This will happen at the TDS layer.
	//
	// SessionInitSQL is optional. The session will be reset even if
	// SessionInitSQL is empty.
	SessionInitSQL string

	// Dialer sets a custom dialer for all network operations.
	// If Dialer is not set, normal net dialers are used.
	Dialer Dialer
}

type Dialer interface {
	DialContext(ctx context.Context, network string, addr string) (net.Conn, error)
}

func (c *Connector) getDialer(p *msdsn.Config) Dialer {
	_ = "STUB: not implemented"
	return *new(Dialer)
}

type Conn struct {
	connector      *Connector
	sess           *tdsSession
	transactionCtx context.Context
	resetSession   bool

	processQueryText bool
	connectionGood   bool

	outs outputs
}

type outputs struct {
	params       map[string]interface{}
	returnStatus *ReturnStatus
	msgq         *sqlexp.ReturnMessage
}

// IsValid satisfies the driver.Validator interface.
func (c *Conn) IsValid() bool { _ = "STUB: not implemented"; return false }

// checkBadConn marks the connection as bad based on the characteristics
// of the supplied error. Bad connections will be dropped from the connection
// pool rather than reused.
//
// If bad connection retry is enabled and the error + connection state permits
// retrying, checkBadConn will return a RetryableError that allows database/sql
// to automatically retry the query with another connection.
func (c *Conn) checkBadConn(ctx context.Context, err error, mayRetry bool) error {
	_ = "STUB: not implemented"
	return nil
}

// It is an internal programming error if driver.ErrBadConn
// is ever passed to this function. driver.ErrBadConn should
// only ever be returned in response to a *mssql.Conn.connectionGood == false
// check in the external facing API.

func (c *Conn) clearOuts() { _ = "STUB: not implemented"; return }

func (c *Conn) simpleProcessResp(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (c *Conn) Commit() error { _ = "STUB: not implemented"; return nil }

func (c *Conn) sendCommitRequest() error { _ = "STUB: not implemented"; return nil }

func (c *Conn) Rollback() error { _ = "STUB: not implemented"; return nil }

func (c *Conn) sendRollbackRequest() error { _ = "STUB: not implemented"; return nil }

func (c *Conn) Begin() (driver.Tx, error) { _ = "STUB: not implemented"; return *new(driver.Tx), nil }

func (c *Conn) begin(ctx context.Context, tdsIsolation isoLevel) (tx driver.Tx, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Tx), nil
}

func (c *Conn) sendBeginRequest(ctx context.Context, tdsIsolation isoLevel) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Conn) processBeginResponse(ctx context.Context) (driver.Tx, error) {
	_ = "STUB: not implemented"
	return *new(driver.Tx), nil
}

// successful BEGINXACT request will return sess.tranid
// for started transaction

func (d *Driver) open(ctx context.Context, dsn string) (*Conn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// connect to the server, using the provided context for dialing only.
func (d *Driver) connect(ctx context.Context, c *Connector, params msdsn.Config) (*Conn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// main server failed, try fail-over partner

// fail-over partner also failed, now fail

func (c *Conn) Close() error { _ = "STUB: not implemented"; return nil }

type Stmt struct {
	c          *Conn
	query      string
	paramCount int
	notifSub   *queryNotifSub
}

type queryNotifSub struct {
	msgText string
	options string
	timeout uint32
}

func (c *Conn) Prepare(query string) (driver.Stmt, error) {
	_ = "STUB: not implemented"
	return *new(driver.Stmt), nil
}

func (c *Conn) prepareContext(ctx context.Context, query string) (*Stmt, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Stmt) Close() error { _ = "STUB: not implemented"; return nil }

func (s *Stmt) SetQueryNotification(id, options string, timeout time.Duration) {
	_ = "STUB: not implemented"
	// 2.2.5.3.1 Query Notifications Header
	// https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-tds/e168d373-a7b7-41aa-b6ca-25985466a7e0
	// Timeout in milliseconds in TDS protocol.
	return
}

func (s *Stmt) NumInput() int { _ = "STUB: not implemented"; return 0 }

func (s *Stmt) sendQuery(ctx context.Context, args []namedValue) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// no need to check number of parameters here, it is checked by database/sql

// isProc takes the query text in s and determines if it is a stored proc name
// or SQL text.
func isProc(s string) bool { _ = "STUB: not implemented"; return false }

// No newlines or string sequences.

func (s *Stmt) makeRPCParams(args []namedValue, isProc bool) ([]param, []string, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

type namedValue struct {
	Name    string
	Ordinal int
	Value   driver.Value
}

func convertOldArgs(args []driver.Value) []namedValue { _ = "STUB: not implemented"; return nil }

func (s *Stmt) Query(args []driver.Value) (driver.Rows, error) {
	_ = "STUB: not implemented"
	return *new(driver.Rows), nil
}

func (s *Stmt) queryContext(ctx context.Context, args []namedValue) (rows driver.Rows, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Rows), nil
}

func (s *Stmt) processQueryResponse(ctx context.Context) (res driver.Rows, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Rows), nil
}

// For apps using a message queue, return right away and let Rowsq do all the work

// process metadata

// By ignoring DONE token we effectively
// skip empty result-sets.
// This improves results in queries like that:
// set nocount on; select 1
// see TestIgnoreEmptyResults test
//case doneStruct:
//break loop

// need to cleanup cancellable context

// need to cleanup cancellable context

func (s *Stmt) Exec(args []driver.Value) (driver.Result, error) {
	_ = "STUB: not implemented"
	return *new(driver.Result), nil
}

func (s *Stmt) exec(ctx context.Context, args []namedValue) (res driver.Result, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Result), nil
}

func (s *Stmt) processExec(ctx context.Context) (res driver.Result, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Result), nil
}

// Rows represents the non-experimental data/sql model for Query and QueryContext
type Rows struct {
	stmt     *Stmt
	cols     []columnStruct
	reader   *tokenProcessor
	nextCols []columnStruct
	cancel   func()
}

func (rc *Rows) Close() error {
	_ = "STUB: not implemented"
	// need to add a test which returns lots of rows
	// and check closing after reading only few rows
	return nil
}

// continue consuming tokens

func (rc *Rows) Columns() (res []string) { _ = "STUB: not implemented"; return nil }

func (rc *Rows) Next(dest []driver.Value) error { _ = "STUB: not implemented"; return nil }

// processQueryResponse may have delegated all the token reading to us

func (rc *Rows) HasNextResultSet() bool { _ = "STUB: not implemented"; return false }

func (rc *Rows) NextResultSet() error { _ = "STUB: not implemented"; return nil }

// It should return
// the value type that can be used to scan types into. For example, the database
// column type "bigint" this should return "reflect.TypeOf(int64(0))".
func (r *Rows) ColumnTypeScanType(index int) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}

// RowsColumnTypeDatabaseTypeName may be implemented by Rows. It should return the
// database system type name without the length. Type names should be uppercase.
// Examples of returned types: "VARCHAR", "NVARCHAR", "VARCHAR2", "CHAR", "TEXT",
// "DECIMAL", "SMALLINT", "INT", "BIGINT", "BOOL", "[]BIGINT", "JSONB", "XML",
// "TIMESTAMP".
func (r *Rows) ColumnTypeDatabaseTypeName(index int) string { _ = "STUB: not implemented"; return "" }

// RowsColumnTypeLength may be implemented by Rows. It should return the length
// of the column type if the column is a variable length type. If the column is
// not a variable length type ok should return false.
// If length is not limited other than system limits, it should return math.MaxInt64.
// The following are examples of returned values for various types:
//
//	TEXT          (math.MaxInt64, true)
//	varchar(10)   (10, true)
//	nvarchar(10)  (10, true)
//	decimal       (0, false)
//	int           (0, false)
//	bytea(30)     (30, true)
func (r *Rows) ColumnTypeLength(index int) (int64, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// It should return
// the precision and scale for decimal types. If not applicable, ok should be false.
// The following are examples of returned values for various types:
//
//	decimal(38, 4)    (38, 4, true)
//	int               (0, 0, false)
//	decimal           (math.MaxInt64, math.MaxInt64, true)
func (r *Rows) ColumnTypePrecisionScale(index int) (int64, int64, bool) {
	_ = "STUB: not implemented"
	return 0, 0, false
}

// The nullable value should
// be true if it is known the column may be null, or false if the column is known
// to be not nullable.
// If the column nullability is unknown, ok should be false.
func (r *Rows) ColumnTypeNullable(index int) (nullable, ok bool) {
	_ = "STUB: not implemented"
	return false, false
}

func makeStrParam(val string) (res param) { _ = "STUB: not implemented"; return *new(param) }

func (s *Stmt) makeParam(val driver.Value) (res param, err error) {
	_ = "STUB: not implemented"
	return *new(param), nil
}

// only null values should be getting here

// only null values should be getting here

// only null values should be getting here

// only null values should be getting here

type Result struct {
	c            *Conn
	rowsAffected int64
}

func (r *Result) RowsAffected() (int64, error) { _ = "STUB: not implemented"; return 0, nil }

var _ driver.Pinger = &Conn{}

// Ping is used to check if the remote server is available and satisfies the Pinger interface.
func (c *Conn) Ping(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

var _ driver.ConnBeginTx = &Conn{}

func convertIsolationLevel(level sql.IsolationLevel) (isoLevel, error) {
	_ = "STUB: not implemented"
	return *new(isoLevel), nil
}

// BeginTx satisfies ConnBeginTx.
func (c *Conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	_ = "STUB: not implemented"
	return *new(driver.Tx), nil
}

func (c *Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	_ = "STUB: not implemented"
	return *new(driver.Stmt), nil
}

func (s *Stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	_ = "STUB: not implemented"
	return *new(driver.Rows), nil
}

func (s *Stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	_ = "STUB: not implemented"
	return *new(driver.Result), nil
}

// Rowsq implements the sqlexp messages model for Query and QueryContext
// Theory: We could also implement the non-experimental model this way
type Rowsq struct {
	stmt        *Stmt
	cols        []columnStruct
	reader      *tokenProcessor
	nextCols    []columnStruct
	cancel      func()
	requestDone bool
	inResultSet bool
}

func (rc *Rowsq) Close() error { _ = "STUB: not implemented"; return nil }

// continue consuming tokens

// data/sql calls Columns during the app's call to Next
func (rc *Rowsq) Columns() (res []string) { _ = "STUB: not implemented"; return nil }

func (rc *Rowsq) Next(dest []driver.Value) error { _ = "STUB: not implemented"; return nil }

// Ignore non-fatal server errors. Fatal errors are of type ServerError

// In Message Queue mode, we always claim another resultset could be on the way
// to avoid Rows being closed prematurely
func (rc *Rowsq) HasNextResultSet() bool { _ = "STUB: not implemented"; return false }

// Scans to the next set of columns in the stream
// Note that the caller may not have read all the rows in the prior set
func (rc *Rowsq) NextResultSet() error { _ = "STUB: not implemented"; return nil }

// we should have a columns token in the channel if we aren't at the end

// It should return
// the value type that can be used to scan types into. For example, the database
// column type "bigint" this should return "reflect.TypeOf(int64(0))".
func (r *Rowsq) ColumnTypeScanType(index int) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}

// RowsColumnTypeDatabaseTypeName may be implemented by Rows. It should return the
// database system type name without the length. Type names should be uppercase.
// Examples of returned types: "VARCHAR", "NVARCHAR", "VARCHAR2", "CHAR", "TEXT",
// "DECIMAL", "SMALLINT", "INT", "BIGINT", "BOOL", "[]BIGINT", "JSONB", "XML",
// "TIMESTAMP".
func (r *Rowsq) ColumnTypeDatabaseTypeName(index int) string { _ = "STUB: not implemented"; return "" }

// RowsColumnTypeLength may be implemented by Rows. It should return the length
// of the column type if the column is a variable length type. If the column is
// not a variable length type ok should return false.
// If length is not limited other than system limits, it should return math.MaxInt64.
// The following are examples of returned values for various types:
//
//	TEXT          (math.MaxInt64, true)
//	varchar(10)   (10, true)
//	nvarchar(10)  (10, true)
//	decimal       (0, false)
//	int           (0, false)
//	bytea(30)     (30, true)
func (r *Rowsq) ColumnTypeLength(index int) (int64, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// It should return
// the precision and scale for decimal types. If not applicable, ok should be false.
// The following are examples of returned values for various types:
//
//	decimal(38, 4)    (38, 4, true)
//	int               (0, 0, false)
//	decimal           (math.MaxInt64, math.MaxInt64, true)
func (r *Rowsq) ColumnTypePrecisionScale(index int) (int64, int64, bool) {
	_ = "STUB: not implemented"
	return 0, 0, false
}

// The nullable value should
// be true if it is known the column may be null, or false if the column is known
// to be not nullable.
// If the column nullability is unknown, ok should be false.
func (r *Rowsq) ColumnTypeNullable(index int) (nullable, ok bool) {
	_ = "STUB: not implemented"
	return false, false
}
