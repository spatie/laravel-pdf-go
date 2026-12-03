---
title: Attaching PDFs to mails
weight: 5
---

Call `Attachment` to generate a native Laravel Go mail attachment:

```go
attachment, err := pdf.From(ctx).View("pdf/invoice", invoice).
    Name("invoice-42.pdf").Attachment(ctx)
if err != nil {
    return err
}

message := mail.Message{
    Subject: "Your invoice",
    Text: "Your invoice is attached.",
    Attachments: []mail.Attachment{attachment},
}
```

Send the message with your application's usual mailer. `Attachment` uses `application/pdf` and defaults to the name `document.pdf`. It renders immediately, so for expensive documents generate the attachment inside a mail job or queue PDF generation first.
