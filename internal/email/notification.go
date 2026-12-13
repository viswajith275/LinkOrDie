package email

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

type StateChange struct {
	Title      string
	URL        string
	FromState  string
	ToState    string
	Outcome    string
	StatusCode string
	Cause      string
	Details    string
	CheckedAt  time.Time
}

type stateChangeEmail struct {
	StateChange
	StateColor template.CSS
	Checked    string
	Headline   string
	FromLabel  string
	ToLabel    string
}

var stateChangeTemplate = template.Must(template.New("state-change").Parse(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="dark"></head>
<body style="margin:0;padding:32px 12px;background:#090909;color:#ffffff;font-family:Inter,-apple-system,BlinkMacSystemFont,'Segoe UI',Arial,sans-serif;line-height:1.5">
	<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" bgcolor="#090909">
	<tr><td align="center" style="padding:0 12px">
	<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="max-width:600px">
		<tr><td style="padding:0 2px 20px">
			<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0"><tr>
				<td style="color:#ffffff;font-size:16px;font-weight:700;letter-spacing:-.3px">LinkOrDie</td>
				<td align="right" style="color:#999999;font-size:11px;font-weight:600;letter-spacing:1px">MONITORING ALERT</td>
			</tr></table>
		</td></tr>
		<tr><td bgcolor="#141414" style="padding:30px 28px;background:#141414;border:1px solid #262626;border-radius:16px">
			<p style="margin:0 0 10px;color:#999999;font-size:11px;font-weight:700;letter-spacing:1.2px;text-transform:uppercase">Link status update</p>
			<h1 style="margin:0 0 8px;color:#ffffff;font-size:26px;font-weight:650;line-height:1.2;letter-spacing:-.8px">{{.Headline}}</h1>
			<p style="margin:0 0 24px;color:#b3b3b3;font-size:14px">A monitored link has changed status. Here are the latest check details.</p>

			<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" bgcolor="#1c1c1c" style="background:#1c1c1c;border:1px solid #262626;border-radius:10px">
			<tr><td style="padding:16px 18px 6px;color:#ffffff;font-size:16px;font-weight:600;overflow-wrap:anywhere">{{.Title}}</td></tr>
			<tr><td style="padding:0 18px 16px;font-size:13px;overflow-wrap:anywhere"><a href="{{.URL}}" style="color:#55b8ff;text-decoration:none">{{.URL}}</a></td></tr>
			</table>

			<table role="presentation" cellspacing="0" cellpadding="0" border="0" style="margin:20px 0 22px"><tr>
				<td style="padding:6px 11px;border:1px solid #333333;border-radius:999px;color:#cfcfcf;font-size:12px;font-weight:600">{{.FromLabel}}</td>
				<td style="padding:0 10px;color:#777777;font-size:14px">→</td>
				<td style="padding:6px 11px;border:1px solid #333333;border-radius:999px;color:{{.StateColor}};font-size:12px;font-weight:700">{{.ToLabel}}</td>
			</tr></table>

			<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="border-top:1px solid #262626">
				<tr><td style="padding:15px 0 8px;color:#999999;font-size:12px">Check result</td><td align="right" style="padding:15px 0 8px;color:#e5e5e5;font-size:13px;font-weight:500">{{.Outcome}}</td></tr>
				{{if .StatusCode}}<tr><td style="padding:5px 0;color:#999999;font-size:12px">HTTP status</td><td align="right" style="padding:5px 0;color:#e5e5e5;font-size:13px">{{.StatusCode}}</td></tr>{{end}}
				{{if .Cause}}<tr><td style="padding:5px 0;color:#999999;font-size:12px">Cause</td><td align="right" style="padding:5px 0;color:#e5e5e5;font-size:13px">{{.Cause}}</td></tr>{{end}}
				<tr><td style="padding:5px 0;color:#999999;font-size:12px">Checked</td><td align="right" style="padding:5px 0;color:#e5e5e5;font-size:13px">{{.Checked}}</td></tr>
			</table>
			{{if .Details}}<table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" bgcolor="#1c1c1c" style="margin-top:16px;background:#1c1c1c;border-radius:8px"><tr><td style="padding:12px 14px;color:#bdbdbd;font-size:12px;line-height:1.55;overflow-wrap:anywhere"><strong style="display:block;margin-bottom:4px;color:#999999;font-size:11px;letter-spacing:.5px;text-transform:uppercase">Additional details</strong>{{.Details}}</td></tr></table>{{end}}
			<table role="presentation" cellspacing="0" cellpadding="0" border="0" style="margin-top:26px"><tr><td bgcolor="#ffffff" style="border-radius:999px"><a href="{{.URL}}" style="display:inline-block;padding:11px 17px;border:1px solid #ffffff;border-radius:999px;background:#ffffff;color:#090909;font-size:13px;font-weight:700;text-decoration:none">Open monitored link&nbsp; →</a></td></tr></table>
		</td></tr>
		<tr><td style="padding:20px 4px 0;color:#777777;font-size:12px;line-height:1.6">This alert was sent because this link is monitored in your LinkOrDie account.<br><span style="color:#555555">Link monitoring with memory.</span></td></tr>
	</table>
	</td></tr>
	</table>
</body>
</html>`))

func (c *Client) SendStateChange(to string, change StateChange) error {
	data := stateChangeEmail{
		StateChange: change,
		StateColor:  stateColor(change.ToState),
		Checked:     change.CheckedAt.Format("Jan 2, 2006 at 15:04 MST"),
		Headline:    stateHeadline(change.ToState),
		FromLabel:   stateLabel(change.FromState),
		ToLabel:     stateLabel(change.ToState),
	}
	var htmlBody bytes.Buffer
	if err := stateChangeTemplate.Execute(&htmlBody, data); err != nil {
		return fmt.Errorf("render state-change email: %w", err)
	}
	textBody := fmt.Sprintf("%s\n\n%s\nStatus: %s → %s\nURL: %s\nCheck result: %s\n",
		data.Headline, change.Title, data.FromLabel, data.ToLabel, change.URL, change.Outcome)
	if change.StatusCode != "" {
		textBody += "HTTP status: " + change.StatusCode + "\n"
	}
	if change.Cause != "" {
		textBody += "Cause: " + change.Cause + "\n"
	}
	textBody += "Checked: " + data.Checked + "\n"
	if change.Details != "" {
		textBody += "Details: " + change.Details + "\n"
	}
	textBody += "\nOpen monitored link: " + change.URL + "\n\nThis alert was sent because this link is monitored in your LinkOrDie account."

	subject := "LinkOrDie: " + data.Headline
	return c.send(to, subject, textBody, htmlBody.String())
}

func stateColor(state string) template.CSS {
	switch state {
	case "alive":
		return template.CSS("#4ade80")
	case "flaky":
		return template.CSS("#fbbf24")
	case "dead":
		return template.CSS("#fb7185")
	default:
		return template.CSS("#a1a1aa")
	}
}

func stateHeadline(state string) string {
	switch state {
	case "alive":
		return "Your link is back online"
	case "flaky":
		return "Your link is unstable"
	case "dead":
		return "Your link is down"
	default:
		return "Your link status changed"
	}
}

func stateLabel(state string) string {
	switch state {
	case "pending":
		return "Pending"
	case "alive":
		return "Alive"
	case "flaky":
		return "Flaky"
	case "dead":
		return "Dead"
	default:
		return state
	}
}
