package pdf

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

type PostProcessor interface {
	Process(context.Context, []byte) ([]byte, error)
	Identity() string
}

type Encrypter interface {
	Encrypt(context.Context, []byte, Encryption) ([]byte, error)
	Decrypt(context.Context, []byte, string) ([]byte, error)
	Identity() string
}

// DefaultEncrypter uses PDF AES-256 revision 6, including object streams.
type DefaultEncrypter struct{}

func (DefaultEncrypter) Identity() string { return "pdfcpu-aes256-r6" }

func pdfConfig() *model.Configuration {
	cfg := model.NewDefaultConfiguration()
	cfg.PreserveInfoDict = true
	return cfg
}

func (DefaultEncrypter) Encrypt(ctx context.Context, data []byte, settings Encryption) ([]byte, error) {
	cfg := pdfConfig()
	cfg.EncryptUsingAES = true
	cfg.EncryptKeyLength = 256
	cfg.UserPW = settings.UserPassword
	cfg.OwnerPW = settings.OwnerPassword
	if cfg.OwnerPW == "" {
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return nil, err
		}
		cfg.OwnerPW = hex.EncodeToString(secret)
	}
	cfg.Permissions = model.PermissionsAll
	if settings.Permissions != nil {
		cfg.Permissions = model.PermissionsNone
		flags := map[Permission]model.PermissionFlags{Print: model.PermissionPrintRev2, Modify: model.PermissionModify, Copy: model.PermissionExtract, Annotate: model.PermissionModAnnFillForm, FillForms: model.PermissionFillRev3, Extract: model.PermissionExtractRev3, Assemble: model.PermissionAssembleRev3, PrintHighResolution: model.PermissionPrintRev2 | model.PermissionPrintRev3}
		for _, p := range settings.Permissions {
			flag, ok := flags[p]
			if !ok {
				return nil, fmt.Errorf("%w: unknown permission %q", ErrInvalid, p)
			}
			cfg.Permissions |= flag
		}
	}
	var out bytes.Buffer
	if err := api.Encrypt(ctx, bytes.NewReader(data), &out, cfg); err != nil {
		return nil, fmt.Errorf("pdf: encrypt: %w", err)
	}
	return out.Bytes(), nil
}

func (DefaultEncrypter) Decrypt(ctx context.Context, data []byte, password string) ([]byte, error) {
	cfg := pdfConfig()
	cfg.UserPW = password
	cfg.OwnerPW = password
	var out bytes.Buffer
	if err := api.Decrypt(ctx, bytes.NewReader(data), &out, cfg); err != nil {
		return nil, fmt.Errorf("pdf: decrypt: %w", err)
	}
	return out.Bytes(), nil
}

func writeMetadata(ctx context.Context, data []byte, m Metadata) ([]byte, error) {
	doc, err := api.ReadValidateAndOptimize(ctx, bytes.NewReader(data), pdfConfig(), nil)
	if err != nil {
		return nil, fmt.Errorf("pdf: metadata: %w", err)
	}
	info := types.NewDict()
	if doc.Info != nil {
		info, err = doc.DereferenceDict(*doc.Info)
		if err != nil {
			return nil, err
		}
	}
	for key, value := range map[string]string{"Title": m.Title, "Author": m.Author, "Subject": m.Subject, "Keywords": m.Keywords, "Creator": m.Creator, "CreationDate": m.CreationDate} {
		if value == "" {
			continue
		}
		encoded, err := types.EscapedUTF16String(value)
		if err != nil {
			return nil, err
		}
		info[key] = types.StringLiteral(*encoded)
	}
	if doc.Info == nil {
		doc.Info, err = doc.IndRefForNewObject(info)
		if err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := api.WriteContext(ctx, doc, &out); err != nil {
		return nil, fmt.Errorf("pdf: write metadata: %w", err)
	}
	return out.Bytes(), nil
}
