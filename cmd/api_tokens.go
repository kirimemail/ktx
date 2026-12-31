package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func APITokensCmd(client *smtpsdk.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("api-tokens command requires subcommand: list, create, update-scopes, regenerate, revoke")
	}

	subCmd := args[0]
	switch subCmd {
	case "list":
		return apiTokensList(client)
	case "create":
		return apiTokensCreate(client, args[1:])
	case "update-scopes":
		return apiTokensUpdateScopes(client, args[1:])
	case "regenerate":
		return apiTokensRegenerate(client, args[1:])
	case "revoke":
		return apiTokensRevoke(client, args[1:])
	default:
		return fmt.Errorf("unknown api-tokens subcommand: %s", subCmd)
	}
}

func apiTokensList(client *smtpsdk.Client) error {
	result, err := client.User().ListAPITokens()
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tPREFIX\tSCOPES\tDOMAINS\tACTIVE\tEXPIRES")
	for _, t := range result.Data {
		scopes := joinList(t.Scopes)
		if t.FullAccess {
			scopes = "unrestricted"
		}
		domains := joinList(t.Domains)
		if t.FullDomainAccess {
			domains = "all"
		}
		expires := "-"
		if t.ExpiresAt != nil {
			expires = *t.ExpiresAt
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%v\t%s\n", t.ID, t.Name, t.TokenPrefix, scopes, domains, t.IsActive, expires)
	}
	return w.Flush()
}

func apiTokensCreate(client *smtpsdk.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ktx api-tokens create <name> [-scopes s1,s2] [-domains d1,d2] [-expires-at RFC3339]")
	}

	req := smtpsdk.UserAPITokenCreateRequest{Name: args[0]}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-scopes":
			if i+1 < len(args) {
				scopes := splitList(args[i+1])
				req.Scopes = &scopes
				i++
			}
		case "-domains":
			if i+1 < len(args) {
				domains := splitList(args[i+1])
				req.Domains = &domains
				i++
			}
		case "-expires-at":
			if i+1 < len(args) {
				req.ExpiresAt = smtpsdk.StringPtr(args[i+1])
				i++
			}
		}
	}

	result, err := client.User().CreateAPIToken(req)
	if err != nil {
		return err
	}

	fmt.Printf("Token created (store the secret now):\n  ID: %d\n  Name: %s\n  Token: %s\n",
		result.Data.ID, result.Data.Name, result.Token)
	return nil
}

func apiTokensUpdateScopes(client *smtpsdk.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ktx api-tokens update-scopes <id> [-scopes s1,s2] [-domains d1,d2]")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	req := smtpsdk.UserAPITokenScopesRequest{}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-scopes":
			if i+1 < len(args) {
				scopes := splitList(args[i+1])
				req.Scopes = &scopes
				i++
			}
		case "-domains":
			if i+1 < len(args) {
				domains := splitList(args[i+1])
				req.Domains = &domains
				i++
			}
		}
	}

	result, err := client.User().UpdateAPITokenScopes(id, req)
	if err != nil {
		return err
	}

	fmt.Printf("Token scopes updated:\n  ID: %d\n  Name: %s\n  Scopes: %s\n  Domains: %s\n",
		result.Data.ID, result.Data.Name, joinList(result.Data.Scopes), joinList(result.Data.Domains))
	return nil
}

func apiTokensRegenerate(client *smtpsdk.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ktx api-tokens regenerate <id>")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	result, err := client.User().RegenerateAPIToken(id)
	if err != nil {
		return err
	}

	fmt.Printf("Token regenerated (store the new secret now):\n  ID: %d\n  Name: %s\n  Token: %s\n",
		result.Data.ID, result.Data.Name, result.Token)
	return nil
}

func apiTokensRevoke(client *smtpsdk.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ktx api-tokens revoke <id>")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	if err := client.User().RevokeAPIToken(id); err != nil {
		return err
	}

	fmt.Printf("Token revoked: %d\n", id)
	return nil
}
