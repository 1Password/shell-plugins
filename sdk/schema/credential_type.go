package schema

import (
	"fmt"
	"net/url"

	"github.com/1Password/shell-plugins/sdk"
)

// CredentialType provides the schema of a credential type that the plugin provides.
type CredentialType struct {
	// What the credential is called within the platform, e.g. "API Key" or "Personal Access Token".
	Name sdk.CredentialName

	// The field(s) on this credential type.
	Fields []CredentialField

	// (Optional) A URL to the documentation about this credential type.
	DocsURL *url.URL

	// (Optional) A URL to the dashboard, console, settings, etc. where this credential type can be created and revoked.
	ManagementURL *url.URL

	// (Optional) A function to scan the system for occurences of this credential type.
	Importer sdk.Importer

	// The default provisioner to use for this credential if the executable doesn't override it.
	DefaultProvisioner sdk.Provisioner

	// (Optional) Set to true when the credential's secret material lives in an external token cache
	// rather than in the 1Password vault item. AWS IAM Identity Center is the canonical example: the
	// vault item only stores configuration (start URL, region, account, role), and the bearer token
	// is read from `~/.aws/sso/cache/<sha1>.json` written by `aws sso login`. When this flag is set,
	// the "has at least 1 secret field" validator does not require a Secret-true field.
	AllowsExternalSecretCache bool
}

// CredentialField provides the schema of a single field on a credential type.
type CredentialField struct {
	// The name of the field, e.g. "Token", "Password", or "Username".
	Name sdk.FieldName

	// Alternative names for this field. Can be used to deprecate field names without breaking existing setups.
	// If there are values present for multiple entries, the first match will be chosen.
	AlternativeNames []string

	// A description of the field.
	MarkdownDescription string

	// Whether this field is secret and should be concealed where possible.
	Secret bool

	// Whether this field is optional.
	Optional bool

	// (Optional) Describes how values of this field look like, such as the length, charset, etc.
	Composition *ValueComposition
}

func (c CredentialType) Field(name string) *CredentialField {
	for _, field := range c.Fields {
		if field.Name.String() == name {
			return &field
		}
	}
	return nil
}

// ValueComposition describes what a value for a certain field looks like. This gets used for various purposes,
// including but not limited to the Save in 1Password functionality and secrets scanning functionality.
type ValueComposition struct {
	// The length of the value, if it's guaranteed to be of a fixed length.
	Length int

	// Which characters the value can consist of.
	Charset Charset

	// (Optional) A certain prefix that's always present on the value, as popularized by GitHub.
	Prefix string
}

type Charset struct {
	Uppercase bool
	Lowercase bool
	Digits    bool
	Symbols   bool
	Specific  []rune
}

func (c CredentialType) Validate() (bool, ValidationReport) {
	return c.validate(false)
}

func (c CredentialType) validate(hasExecutableProvisioner bool) (bool, ValidationReport) {
	report := ValidationReport{
		Heading: fmt.Sprintf("Credential: %s", c.Name),
		Checks:  []ValidationCheck{},
	}

	report.AddCheck(ValidationCheck{
		Description: "Has name set",
		Assertion:   c.Name != "",
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "Name is using title case",
		Assertion:   IsTitleCaseString(c.Name.String()),
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has documentation URL set",
		Assertion:   c.DocsURL != nil,
		Severity:    ValidationSeverityWarning,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has management URL set",
		Assertion:   c.ManagementURL != nil,
		Severity:    ValidationSeverityWarning,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has at least 1 field",
		Assertion:   len(c.Fields) > 0,
		Severity:    ValidationSeverityError,
	})

	allFieldsHaveNameSet := true
	allFieldsHaveDescriptionSet := true
	allFieldsInTitleCase := true
	allCompositionsValid := true
	hasSecretField := false
	for _, f := range c.Fields {
		if f.Name == "" {
			allFieldsHaveNameSet = false
		}
		if f.MarkdownDescription == "" {
			allFieldsHaveDescriptionSet = false
		}
		if !IsTitleCaseString(f.Name.String()) {
			allFieldsInTitleCase = false
		}
		comp := f.Composition
		if comp != nil {
			cs := comp.Charset
			if !cs.Lowercase && !cs.Uppercase && !cs.Digits && !cs.Symbols && len(cs.Specific) == 0 {
				allCompositionsValid = false
			}
		}
		if f.Secret {
			hasSecretField = true
		}

	}

	report.AddCheck(ValidationCheck{
		Description: "All fields have name set",
		Assertion:   allFieldsHaveNameSet,
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "All field names are using title case",
		Assertion:   allFieldsInTitleCase,
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "All fields have a description set",
		Assertion:   allFieldsHaveDescriptionSet,
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "All specified value compositions are valid",
		Assertion:   allCompositionsValid,
		Severity:    ValidationSeverityError,
	})

	// Most credentials carry a long-lived secret, but some (e.g. AWS IAM Identity Center) keep their
	// token in an external cache and only store configuration in 1Password. Such credentials must
	// opt out by setting AllowsExternalSecretCache=true; the assertion stays an Error otherwise so
	// the guard rail is preserved for the rest of the catalogue.
	report.AddCheck(ValidationCheck{
		Description: "Has at least 1 field that is secret",
		Assertion:   hasSecretField || c.AllowsExternalSecretCache,
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has no duplicate field names",
		Assertion:   c.hasNoDuplicateFieldNames(),
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has a provisioner set",
		Assertion:   c.DefaultProvisioner != nil || hasExecutableProvisioner,
		Severity:    ValidationSeverityError,
	})

	report.AddCheck(ValidationCheck{
		Description: "Has an importer set",
		Assertion:   c.Importer != nil,
		Severity:    ValidationSeverityWarning,
	})

	return report.IsValid(), report
}

func (c CredentialType) hasNoDuplicateFieldNames() bool {
	allFieldNames := make(map[string]struct{})
	for _, f := range c.Fields {
		for _, name := range append(f.AlternativeNames, f.Name.String()) {
			if _, found := allFieldNames[name]; !found {
				allFieldNames[name] = struct{}{}
			} else {
				return false
			}
		}
	}
	return true
}
