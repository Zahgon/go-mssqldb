package mssql

import (
	"context"
)

//go:generate go run golang.org/x/tools/cmd/stringer -type token

type token byte

// token ids
const (
	tokenReturnStatus  token = 121 // 0x79
	tokenColMetadata   token = 129 // 0x81
	tokenOrder         token = 169 // 0xA9
	tokenError         token = 170 // 0xAA
	tokenInfo          token = 171 // 0xAB
	tokenReturnValue   token = 0xAC
	tokenLoginAck      token = 173 // 0xad
	tokenFeatureExtAck token = 174 // 0xae
	tokenRow           token = 209 // 0xd1
	tokenNbcRow        token = 210 // 0xd2
	tokenEnvChange     token = 227 // 0xE3
	tokenSSPI          token = 237 // 0xED
	tokenFedAuthInfo   token = 238 // 0xEE
	tokenDone          token = 253 // 0xFD
	tokenDoneProc      token = 254
	tokenDoneInProc    token = 255
)

// done flags
// https://msdn.microsoft.com/en-us/library/dd340421.aspx
const (
	doneFinal    = 0
	doneMore     = 1
	doneError    = 2
	doneInxact   = 4
	doneCount    = 0x10
	doneAttn     = 0x20
	doneSrvError = 0x100
)

// ENVCHANGE types
// http://msdn.microsoft.com/en-us/library/dd303449.aspx
const (
	envTypDatabase           = 1
	envTypLanguage           = 2
	envTypCharset            = 3
	envTypPacketSize         = 4
	envSortId                = 5
	envSortFlags             = 6
	envSqlCollation          = 7
	envTypBeginTran          = 8
	envTypCommitTran         = 9
	envTypRollbackTran       = 10
	envEnlistDTC             = 11
	envDefectTran            = 12
	envDatabaseMirrorPartner = 13
	envPromoteTran           = 15
	envTranMgrAddr           = 16
	envTranEnded             = 17
	envResetConnAck          = 18
	envStartedInstanceName   = 19
	envRouting               = 20
)

const (
	fedAuthInfoSTSURL = 0x01
	fedAuthInfoSPN    = 0x02
)

// COLMETADATA flags
// https://msdn.microsoft.com/en-us/library/dd357363.aspx
const (
	colFlagNullable = 1
	// TODO implement more flags
)

// interface for all tokens
type tokenStruct interface{}

type orderStruct struct {
	ColIds []uint16
}

type doneStruct struct {
	Status   uint16
	CurCmd   uint16
	RowCount uint64
	errors   []Error
}

func (d doneStruct) isError() bool { _ = "STUB: not implemented"; return false }

func (d doneStruct) getError() Error { _ = "STUB: not implemented"; return *new(Error) }

// should this return the most severe error?

type doneInProcStruct doneStruct

// ENVCHANGE stream
// http://msdn.microsoft.com/en-us/library/dd303449.aspx
func processEnvChg(ctx context.Context, sess *tdsSession) { _ = "STUB: not implemented"; return }

// currently ignored
// new value

// old value

// currently ignored
// new value

// old value

// currently ignored
// new value

// old value, should be 0

// currently ignored
// new value

// old value, should be 0

// currently ignored

// SQL Collation data should contain 5 bytes in length

// 4 bytes, contains: LCID ColFlags Version

// 1 byte, contains: sortID

// old value, should be 0

// currently ignored
// new value, should be 0

// old value

// currently ignored
// new value

// old value, should be 0

// currently ignored
// old value, should be 0

// dtc token
// spec says it should be L_VARBYTE, so this code might be wrong

// currently ignored
// old value, should be 0

// XACT_MANAGER_ADDRESS = B_VARBYTE

// currently ignored
// old value, B_VARBYTE

// should be 0

// currently ignored
// old value, should be 0

// should be 0

// currently ignored
// old value, should be 0

// instance name

// RoutingData message is:
// ValueLength                 USHORT
// Protocol (TCP = 0)          BYTE
// ProtocolProperty (new port) USHORT
// AlternateServer             US_VARCHAR

// consume the OLDVALUE = %x00 %x00

// ignore rest of records because we don't know how to skip those

// http://msdn.microsoft.com/en-us/library/dd358180.aspx
func parseReturnStatus(r *tdsBuffer) ReturnStatus {
	_ = "STUB: not implemented"
	return *new(ReturnStatus)
}

func parseOrder(r *tdsBuffer) (res orderStruct) {
	_ = "STUB: not implemented"
	return *new(orderStruct)
}

// https://msdn.microsoft.com/en-us/library/dd340421.aspx
func parseDone(r *tdsBuffer) (res doneStruct) { _ = "STUB: not implemented"; return *new(doneStruct) }

// https://msdn.microsoft.com/en-us/library/dd340553.aspx
func parseDoneInProc(r *tdsBuffer) (res doneInProcStruct) {
	_ = "STUB: not implemented"
	return *new(doneInProcStruct)
}

type sspiMsg []byte

func parseSSPIMsg(r *tdsBuffer) sspiMsg { _ = "STUB: not implemented"; return *new(sspiMsg) }

type fedAuthInfoStruct struct {
	STSURL    string
	ServerSPN string
}

type fedAuthInfoOpt struct {
	fedAuthInfoID          byte
	dataLength, dataOffset uint32
}

func parseFedAuthInfo(r *tdsBuffer) fedAuthInfoStruct {
	_ = "STUB: not implemented"
	return *new(fedAuthInfoStruct)
}

// Each fedAuthInfoOpt is one byte to indicate the info ID,
// then a four byte offset and a four byte length.

// returns via panic

// returns via panic

type loginAckStruct struct {
	Interface  uint8
	TDSVersion uint32
	ProgName   string
	ProgVer    uint32
}

func parseLoginAck(r *tdsBuffer) loginAckStruct {
	_ = "STUB: not implemented"
	return *new(loginAckStruct)
}

// https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-tds/2eb82f8e-11f0-46dc-b42d-27302fa4701a
type fedAuthAckStruct struct {
	Nonce     []byte
	Signature []byte
}

func parseFeatureExtAck(r *tdsBuffer) map[byte]interface{} { _ = "STUB: not implemented"; return nil }

// In theory we need to know the federated authentication library to
// know how to parse, but the alternatives provide compatible structures.

// Skip unprocessed bytes

// http://msdn.microsoft.com/en-us/library/dd357363.aspx
func parseColMetadata72(r *tdsBuffer) (columns []columnStruct) {
	_ = "STUB: not implemented"
	return nil
}

// no metadata is sent

// parsing TYPE_INFO structure

// http://msdn.microsoft.com/en-us/library/dd357254.aspx
func parseRow(r *tdsBuffer, columns []columnStruct, row []interface{}) {
	_ = "STUB: not implemented"
	return
}

// http://msdn.microsoft.com/en-us/library/dd304783.aspx
func parseNbcRow(r *tdsBuffer, columns []columnStruct, row []interface{}) {
	_ = "STUB: not implemented"
	return
}

// http://msdn.microsoft.com/en-us/library/dd304156.aspx
func parseError72(r *tdsBuffer) (res Error) { _ = "STUB: not implemented"; return *new(Error) }

// ignore length

// http://msdn.microsoft.com/en-us/library/dd304156.aspx
func parseInfo(r *tdsBuffer) (res Error) { _ = "STUB: not implemented"; return *new(Error) }

// ignore length

// https://msdn.microsoft.com/en-us/library/dd303881.aspx
func parseReturnValue(r *tdsBuffer) (nv namedValue) {
	_ = "STUB: not implemented"
	/*
		ParamOrdinal
		ParamName
		Status
		UserType
		Flags
		TypeInfo
		CryptoMetadata
		Value
	*/return *new(namedValue)
}

// UserType (uint16 prior to 7.2)

func processSingleResponse(ctx context.Context, sess *tdsSession, ch chan tokenStruct, outs outputs) {
	_ = "STUB: not implemented"
	return
}

// For now we ignore ctx->Done errors that ReturnMessageEnqueue might return
// It's not clear how to handle them correctly here, and data/sql seems
// to set Rows.Err correctly when ctx expires already

// Remove the leading "@".

type tokenProcessor struct {
	tokChan    chan tokenStruct
	ctx        context.Context
	sess       *tdsSession
	outs       outputs
	lastRow    []interface{}
	rowCount   int64
	firstError error
	// whether to skip sending attention when ctx is done
	noAttn bool
}

func startReading(sess *tdsSession, ctx context.Context, outs outputs) *tokenProcessor {
	_ = "STUB: not implemented"
	return nil
}

func (t *tokenProcessor) iterateResponse() error { _ = "STUB: not implemented"; return nil }

/*case error:
if resultError == nil {
	resultError = token
}*/

func (t tokenProcessor) nextToken() (tokenStruct, error) {
	_ = "STUB: not implemented"
	// we do this separate non-blocking check on token channel to
	// prioritize it over cancellation channel
	return *new(tokenStruct), nil
}

// this is an error and not a token

// there are no tokens on the channel, will need to wait

// this is an error and not a token

// completed reading response

// It seems the Message function on t.outs.msgq doesn't get the Done if it comes here instead

// unable to send attention, current connection is bad
// notify caller and close channel

// now the server should send cancellation confirmation
// it is possible that we already received full response
// just before we sent cancellation request
// in this case current response would not contain confirmation
// and we would need to read one more response

// first lets finish reading current response and look
// for confirmation in it

// we got confirmation in current response

// we did not get cancellation confirmation in the current response
// read one more response, it must be there

// we did not get cancellation confirmation, something is not
// right, this connection is not usable anymore

func readCancelConfirmation(tokChan chan tokenStruct) bool { _ = "STUB: not implemented"; return false }

// just skip token

// got cancellation confirmation, exit
