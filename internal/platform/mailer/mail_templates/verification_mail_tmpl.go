package mailtemplates

import "html/template"

type VerificationEmailData struct {
	AppName       string
	RecipientName string
	Code          string
	ExpiresIn     string // e.g., "15 minutes"
	SupportEmail  string
	Purpose       string
}

var VerificationTmpl = template.Must(template.New("verification").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Verify your email</title>
</head>
<body style="margin:0;padding:0;background-color:#f4f6f8;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#111827;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:520px;background:#ffffff;border-radius:10px;border:1px solid #e5e7eb;overflow:hidden;">
          <tr>
            <td style="padding:24px 28px;background:#111827;color:#ffffff;">
              <h1 style="margin:0;font-size:18px;font-weight:600;">{{.AppName}}</h1>
            </td>
          </tr>
          <tr>
            <td style="padding:28px;">
              <p style="margin:0 0 12px;font-size:15px;line-height:1.5;">
                Hi{{if .RecipientName}} {{.RecipientName}}{{end}},
              </p>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.5;color:#374151;">
                Use the verification code below to {{.Purpose}}. This code expires in <strong>{{.ExpiresIn}}</strong>.
              </p>

              <div style="margin:24px 0;padding:18px;text-align:center;background:#f9fafb;border:1px dashed #d1d5db;border-radius:8px;">
                <span style="font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:32px;font-weight:700;letter-spacing:8px;color:#111827;">
                  {{.Code}}
                </span>
              </div>

              <p style="margin:0;font-size:13px;line-height:1.5;color:#6b7280;">
                If you didn't request this code, you can safely ignore this email.
                {{- if .SupportEmail}} Need help? Contact <a href="mailto:{{.SupportEmail}}" style="color:#111827;">{{.SupportEmail}}</a>.{{end}}
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))
