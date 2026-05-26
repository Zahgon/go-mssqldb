//go:build !windows
// +build !windows

package mssql

import (
	"errors"
	"time"
	//lint:ignore SA1019 MD4 is used by legacy NTLM
)

const (
	_NEGOTIATE_MESSAGE    = 1
	_CHALLENGE_MESSAGE    = 2
	_AUTHENTICATE_MESSAGE = 3
)

const (
	_NEGOTIATE_UNICODE                  = 0x00000001
	_NEGOTIATE_OEM                      = 0x00000002
	_NEGOTIATE_TARGET                   = 0x00000004
	_NEGOTIATE_SIGN                     = 0x00000010
	_NEGOTIATE_SEAL                     = 0x00000020
	_NEGOTIATE_DATAGRAM                 = 0x00000040
	_NEGOTIATE_LMKEY                    = 0x00000080
	_NEGOTIATE_NTLM                     = 0x00000200
	_NEGOTIATE_ANONYMOUS                = 0x00000800
	_NEGOTIATE_OEM_DOMAIN_SUPPLIED      = 0x00001000
	_NEGOTIATE_OEM_WORKSTATION_SUPPLIED = 0x00002000
	_NEGOTIATE_ALWAYS_SIGN              = 0x00008000
	_NEGOTIATE_TARGET_TYPE_DOMAIN       = 0x00010000
	_NEGOTIATE_TARGET_TYPE_SERVER       = 0x00020000
	_NEGOTIATE_EXTENDED_SESSIONSECURITY = 0x00080000
	_NEGOTIATE_IDENTIFY                 = 0x00100000
	_REQUEST_NON_NT_SESSION_KEY         = 0x00400000
	_NEGOTIATE_TARGET_INFO              = 0x00800000
	_NEGOTIATE_VERSION                  = 0x02000000
	_NEGOTIATE_128                      = 0x20000000
	_NEGOTIATE_KEY_EXCH                 = 0x40000000
	_NEGOTIATE_56                       = 0x80000000
)

const _NEGOTIATE_FLAGS = _NEGOTIATE_UNICODE |
	_NEGOTIATE_NTLM |
	_NEGOTIATE_OEM_DOMAIN_SUPPLIED |
	_NEGOTIATE_OEM_WORKSTATION_SUPPLIED |
	_NEGOTIATE_ALWAYS_SIGN |
	_NEGOTIATE_EXTENDED_SESSIONSECURITY

type ntlmAuth struct {
	Domain      string
	UserName    string
	Password    string
	Workstation string
}

func getAuth(user, password, service, workstation string) (auth, bool) {
	_ = "STUB: not implemented"
	return *new(auth), false
}

func utf16le(val string) []byte { _ = "STUB: not implemented"; return nil }

func (auth *ntlmAuth) InitialBytes() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// Domain Name Fields

// Workstation Fields

// Version

// Payload

var errorNTLM = errors.New("NTLM protocol error")

func createDesKey(bytes, material []byte) { _ = "STUB: not implemented"; return }

func encryptDes(key []byte, cleartext []byte, ciphertext []byte) { _ = "STUB: not implemented"; return }

func response(challenge [8]byte, hash [21]byte) (ret [24]byte) {
	_ = "STUB: not implemented"
	return nil
}

func lmHash(password string) (hash [21]byte) { _ = "STUB: not implemented"; return nil }

func lmResponse(challenge [8]byte, password string) [24]byte { _ = "STUB: not implemented"; return nil }

func ntlmHash(password string) (hash [21]byte) { _ = "STUB: not implemented"; return nil }

func ntResponse(challenge [8]byte, password string) [24]byte { _ = "STUB: not implemented"; return nil }

func clientChallenge() (nonce [8]byte) { _ = "STUB: not implemented"; return nil }

func ntlmSessionResponse(clientNonce [8]byte, serverChallenge [8]byte, password string) [24]byte {
	_ = "STUB: not implemented"
	return nil
}

func ntlmHashNoPadding(val string) []byte { _ = "STUB: not implemented"; return nil }

func hmacMD5(passwordHash, data []byte) []byte { _ = "STUB: not implemented"; return nil }

func getNTLMv2AndLMv2ResponsePayloads(userDomain, username, password string, challenge, nonce [8]byte, targetInfoFields []byte, timestamp time.Time) (ntlmV2Payload, lmV2Payload []byte) {
	_ = "STUB: not implemented"
	// NTLMv2 response payload: http://davenport.sourceforge.net/ntlm.html#theNtlmv2Response
	return nil, nil
}

// LMv2 response payload: http://davenport.sourceforge.net/ntlm.html#theLmv2Response

func negotiateExtendedSessionSecurity(flags uint32, message []byte, challenge [8]byte, username, password, userDom string) (lm, nt []byte, err error) {
	_ = "STUB: not implemented"
	return nil,

		// Official specification: https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-nlmp/b38c36ed-2804-4868-a9ff-8dd3182128e4
		// Unofficial walk through referenced by https://www.freetds.org/userguide/domains.htm: http://davenport.sourceforge.net/ntlm.html
		nil, nil
}

func getNTLMv2TargetInfoFields(type2Message []byte) (info []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func buildNTLMResponsePayload(lm, nt []byte, flags uint32, domain, workstation, username string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Lm Challenge Response Fields

// Nt Challenge Response Fields

// Domain Name Fields

// User Name Fields

// Workstation Fields

// Encrypted Random Session Key Fields

// Negotiate Flags

// Version

// MIC

// Payload

func (auth *ntlmAuth) NextBytes(bytes []byte) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (auth *ntlmAuth) Free() { _ = "STUB: not implemented"; return }
