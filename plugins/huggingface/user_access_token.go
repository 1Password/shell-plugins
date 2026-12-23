package huggingface

import (
	"context"
	"os"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func UserAccessToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.APIToken,
		DocsURL:       sdk.URL("https://huggingface.co/docs/hub/security-tokens"),
		ManagementURL: sdk.URL("https://huggingface.co/settings/tokens"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.UserAccessToken,
				MarkdownDescription: "Token used to authenticate to HuggingFace.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 37,
					Prefix: "hf_",
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Symbols:   true,
					},
				},
			},
			{
				Name:                fieldname.Endpoint,
				MarkdownDescription: "Endpoint used to connect to HuggingFace CLI",
				Optional:            true,
				Secret:              false,
				Composition: &schema.ValueComposition{
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
						Symbols:   true,
					},
				},
			},
			{
				Name:                fieldname.APIUrl,
				MarkdownDescription: "HF Inference Endpoint used to connect to HuggingFace CLI",
				Optional:            true,
				Secret:              false,
				Composition: &schema.ValueComposition{
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
						Symbols:   true,
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			TryHuggingFaceEnvVars(),
			TryHuggingFaceTokenFile(),
		)}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"HF_TOKEN":              fieldname.UserAccessToken,
	"HF_ENDPOINT":           fieldname.Endpoint,
	"HF_INFERENCE_ENDPOINT": fieldname.APIUrl,
}

func TryHuggingFaceEnvVars() sdk.Importer {
	return func(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
		tokenEnvVar := "HF_TOKEN"
		token := os.Getenv(tokenEnvVar)
		if token == "" {
			if legacyToken := os.Getenv("HUGGING_FACE_HUB_TOKEN"); legacyToken != "" {
				tokenEnvVar = "HUGGING_FACE_HUB_TOKEN"
				token = legacyToken
			}
		}

		candidateFields := make(map[sdk.FieldName]string)
		if token != "" {
			candidateFields[fieldname.UserAccessToken] = token
		}
		if endpoint := os.Getenv("HF_ENDPOINT"); endpoint != "" {
			candidateFields[fieldname.Endpoint] = endpoint
		}
		if apiURL := os.Getenv("HF_INFERENCE_ENDPOINT"); apiURL != "" {
			candidateFields[fieldname.APIUrl] = apiURL
		}

		attempt := out.NewAttempt(importer.SourceEnvVars(tokenEnvVar, "HF_ENDPOINT", "HF_INFERENCE_ENDPOINT"))
		if len(candidateFields) > 0 {
			attempt.AddCandidate(sdk.ImportCandidate{
				Fields: candidateFields,
			})
		}
	}
}

func TryHuggingFaceTokenFile() sdk.Importer {
	return importer.TryFile("~/.cache/huggingface/token", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		fileData := string(contents)

		out.AddCandidate(sdk.ImportCandidate{
			Fields: map[sdk.FieldName]string{
				fieldname.UserAccessToken: fileData,
			},
		})
	})

}
