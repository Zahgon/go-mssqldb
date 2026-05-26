package azuread

import (
	"context"

	"github.com/denisenkom/go-mssqldb/msdsn"
)

const (
	ActiveDirectoryDefault     = "ActiveDirectoryDefault"
	ActiveDirectoryIntegrated  = "ActiveDirectoryIntegrated"
	ActiveDirectoryPassword    = "ActiveDirectoryPassword"
	ActiveDirectoryInteractive = "ActiveDirectoryInteractive"
	// ActiveDirectoryMSI is a synonym for ActiveDirectoryManagedIdentity
	ActiveDirectoryMSI             = "ActiveDirectoryMSI"
	ActiveDirectoryManagedIdentity = "ActiveDirectoryManagedIdentity"
	// ActiveDirectoryApplication is a synonym for ActiveDirectoryServicePrincipal
	ActiveDirectoryApplication                 = "ActiveDirectoryApplication"
	ActiveDirectoryServicePrincipal            = "ActiveDirectoryServicePrincipal"
	ActiveDirectoryServicePrincipalAccessToken = "ActiveDirectoryServicePrincipalAccessToken"
	scopeDefaultSuffix                         = "/.default"
)

type azureFedAuthConfig struct {
	adalWorkflow byte
	mssqlConfig  msdsn.Config
	// The detected federated authentication library
	fedAuthLibrary  int
	fedAuthWorkflow string
	// Service principal logins
	clientID        string
	tenantID        string
	clientSecret    string
	certificatePath string

	// AD password/managed identity/interactive
	user                string
	password            string
	applicationClientID string
}

// parse returns a config based on an msdsn-style connection string
func parse(dsn string) (*azureFedAuthConfig, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *azureFedAuthConfig) validateParameters(params map[string]string) error {
	_ = "STUB: not implemented"
	return nil
}

// Active Directory Integrated authentication is not fully supported:
// you can only use this by also implementing an a token provider
// and supplying it via ActiveDirectoryTokenProvider in the Connection.

// When using MSI, to request a specific client ID or user-assigned identity,
// provide the ID in the "user id" parameter

// Split the clientID@tenantID format
// If no tenant is provided we'll use the one from the server

// user is an optional login hint

// we don't really have a password but we need to use some value.

func splitTenantAndClientID(user string) (string, string) {
	_ = "STUB: not implemented"
	// Split the user name into client id and tenant id at the @ symbol
	return "", ""
}

func splitAuthorityAndTenant(authorityUrl string) (string, string) {
	_ = "STUB: not implemented"
	return "", ""
}

func (p *azureFedAuthConfig) provideActiveDirectoryToken(ctx context.Context, serverSPN, stsURL string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// client secret connection strings may override the server tenant

// Integrated just uses Default until azidentity adds Windows-specific authentication
