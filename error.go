package mssql

// Error represents an SQL Server error. This
// type includes methods for reading the contents
// of the struct, which allows calling programs
// to check for specific error conditions without
// having to import this package directly.
type Error struct {
	Number     int32
	State      uint8
	Class      uint8
	Message    string
	ServerName string
	ProcName   string
	LineNo     int32
	// All lists all errors that were received from first to last.
	// This includes the last one, which is described in the other members.
	All []Error
}

func (e Error) Error() string { _ = "STUB: not implemented"; return "" }

func (e Error) String() string {
	_ = "STUB: not implemented"

	// SQLErrorNumber returns the SQL Server error number.
	return ""
}

func (e Error) SQLErrorNumber() int32 { _ = "STUB: not implemented"; return 0 }

func (e Error) SQLErrorState() uint8 { _ = "STUB: not implemented"; return 0 }

func (e Error) SQLErrorClass() uint8 { _ = "STUB: not implemented"; return 0 }

func (e Error) SQLErrorMessage() string { _ = "STUB: not implemented"; return "" }

func (e Error) SQLErrorServerName() string { _ = "STUB: not implemented"; return "" }

func (e Error) SQLErrorProcName() string { _ = "STUB: not implemented"; return "" }

func (e Error) SQLErrorLineNo() int32 { _ = "STUB: not implemented"; return 0 }

type StreamError struct {
	InnerError error
}

func (e StreamError) Error() string { _ = "STUB: not implemented"; return "" }

func badStreamPanic(err error) { _ = "STUB: not implemented"; return }

func badStreamPanicf(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

// ServerError is returned when the server got a fatal error
// that aborts the process and severs the connection.
//
// To get the errors returned before the process was aborted,
// unwrap this error or call errors.As with a pointer to an
// mssql.Error variable.
type ServerError struct {
	sqlError Error
}

func (e ServerError) Error() string { _ = "STUB: not implemented"; return "" }

func (e ServerError) Unwrap() error {
	_ = "STUB: not implemented"

	// RetryableError is returned when an error was caused by a bad
	// connection at the start of a query and can be safely retried
	// using database/sql's automatic retry logic.
	//
	// In many cases database/sql's retry logic will transparently
	// handle this error, the retried call will return successfully,
	// and you won't even see this error. However, you may see this
	// error if the retry logic cannot successfully handle the error.
	// In that case you can get the underlying error by calling this
	// error's UnWrap function.
	return nil
}

type RetryableError struct {
	err error
}

func (r RetryableError) Error() string { _ = "STUB: not implemented"; return "" }

func (r RetryableError) Unwrap() error { _ = "STUB: not implemented"; return nil }

func (r RetryableError) Is(err error) bool { _ = "STUB: not implemented"; return false }
