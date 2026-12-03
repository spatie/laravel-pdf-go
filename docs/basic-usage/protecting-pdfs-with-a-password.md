---
title: Protecting PDFs with a password
weight: 9
---

Call `Encrypt` to password-protect a PDF:

```go
err := pdf.From(ctx).View("pdf/invoice", invoice).
    Encrypt(pdf.Encryption{UserPassword: password}).
    Save(ctx, "invoice.pdf")
```

Encryption runs after metadata and post-processing, using AES-256 revision 6. The default implementation is Go-native and handles compressed object streams. It does not need qpdf.

## Owner password and permissions

```go
b.Encrypt(pdf.Encryption{
    UserPassword: userPassword,
    OwnerPassword: ownerPassword,
    Permissions: []pdf.Permission{pdf.Print, pdf.Copy},
})
```

A nil `Permissions` slice grants all permissions. An empty slice grants none. Available permissions are `Annotate`, `Assemble`, `Copy`, `Extract`, `FillForms`, `Modify`, `Print` and `PrintHighResolution`. PDF viewers decide whether to enforce permissions. They are not a substitute for keeping the document private.

If no owner password is supplied, the encrypter generates a random one. An empty user password allows opening without a prompt while retaining owner permissions. Protect queue and cache backends because serialized jobs can contain the passwords and cached documents can contain personal data.

## Supported drivers

Encryption works with all drivers, including custom drivers, because it runs after generation. A custom driver must return valid PDF bytes.

## Decrypting a PDF

```go
contents, err := os.ReadFile("invoice.pdf")
if err != nil {
    return err
}
plain, err := pdf.From(ctx).Decrypt(ctx, contents, password)
```

Pass bytes explicitly. Unlike PHP, Go does not guess whether a string is a path or document contents. Incorrect passwords return an error. Either a user or owner password can decrypt the document.

## Using a custom encrypter

Set `Config.Encrypter` to your implementation of `pdf.Encrypter`. It provides `Encrypt(context.Context, []byte, pdf.Encryption)`, `Decrypt(context.Context, []byte, string)` and `Identity() string`. The first two return `([]byte, error)`.

The identity must change when behavior changes. It separates cache entries and lets queued jobs reject mismatched worker encryption. Your implementation is used for synchronous generation, queued generation and `Factory.Decrypt`.
