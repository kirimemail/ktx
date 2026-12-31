package cmd

import (
	"fmt"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func APIKeysCmd(client *smtpsdk.Client, defaultDomain string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("api-keys command requires subcommand: get, create, update-scopes, revoke")
	}

	subCmd := args[0]
	switch subCmd {
	case "get":
		return apiKeysGet(client, defaultDomain, args[1:])
	case "create":
		return apiKeysCreate(client, defaultDomain, args[1:])
	case "update-scopes":
		return apiKeysUpdateScopes(client, defaultDomain, args[1:])
	case "revoke":
		return apiKeysRevoke(client, defaultDomain, args[1:])
	default:
		return fmt.Errorf("unknown api-keys subcommand: %s", subCmd)
	}
}

func apiKeyDomain(defaultDomain string, args []string) (string, []string) {
	if len(args) > 0 {
		return args[0], args[1:]
	}
	return defaultDomain, args
}

func apiKeysGet(client *smtpsdk.Client, defaultDomain string, args []string) error {
	domain, _ := apiKeyDomain(defaultDomain, args)
	if domain == "" {
		return fmt.Errorf("usage: ktx api-keys get <domain>")
	}

	result, err := client.APIKeys().Get(domain)
	if err != nil {
		return err
	}

	prefix := "-"
	if result.Data.APIKeyPrefix != nil {
		prefix = *result.Data.APIKeyPrefix
	}
	fmt.Printf("Has key: %v\nPrefix: %s\nScopes: %s\nFull access: %v\nAvailable scopes: %s\n",
		result.Data.HasKey, prefix, joinList(result.Data.APIScopes), result.Data.FullAccess, joinList(result.Data.AvailableScopes))
	return nil
}

func apiKeysCreate(client *smtpsdk.Client, defaultDomain string, args []string) error {
	domain, rest := apiKeyDomain(defaultDomain, args)
	if domain == "" {
		return fmt.Errorf("usage: ktx api-keys create <domain> [scopes]")
	}

	req := &smtpsdk.DomainAPIKeyGenerateRequest{}
	if len(rest) > 0 {
		scopes := splitList(rest[0])
		req.Scopes = &scopes
	}

	result, err := client.APIKeys().Create(domain, req)
	if err != nil {
		return err
	}

	scopes := "-"
	if result.APIScopes != nil {
		scopes = joinList(*result.APIScopes)
	}
	fmt.Printf("API key created (store the secret now):\n  Key: %s\n  Secret: %s\n  Scopes: %s\n",
		result.APIKey, result.APISecret, scopes)
	return nil
}

func apiKeysUpdateScopes(client *smtpsdk.Client, defaultDomain string, args []string) error {
	domain, rest := apiKeyDomain(defaultDomain, args)
	if domain == "" {
		return fmt.Errorf("usage: ktx api-keys update-scopes <domain> [scopes]")
	}

	req := smtpsdk.DomainAPIKeyScopesRequest{}
	if len(rest) > 0 {
		scopes := splitList(rest[0])
		req.Scopes = &scopes
	}

	result, err := client.APIKeys().UpdateScopes(domain, req)
	if err != nil {
		return err
	}

	scopes := "unrestricted"
	if result.APIScopes != nil {
		scopes = joinList(*result.APIScopes)
	}
	fmt.Printf("API key scopes updated: %s\n", scopes)
	return nil
}

func apiKeysRevoke(client *smtpsdk.Client, defaultDomain string, args []string) error {
	domain, _ := apiKeyDomain(defaultDomain, args)
	if domain == "" {
		return fmt.Errorf("usage: ktx api-keys revoke <domain>")
	}

	if err := client.APIKeys().Revoke(domain); err != nil {
		return err
	}

	fmt.Printf("API key revoked: %s\n", domain)
	return nil
}
