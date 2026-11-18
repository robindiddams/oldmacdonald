package cmd

import (
	"fmt"
	"strings"
)

func farmhousePage(traffic []trafficEntry, allowed []string) string {
	allowedRows := ""
	for _, h := range allowed {
		allowedRows += fmt.Sprintf(
			`<tr><td>%s</td><td style="text-align: right;"><a href="/deny?host=%s" style="font-size: 11px;">[remove]</a></td></tr>`,
			escapeHTML(h), h)
	}
	if allowedRows == "" {
		allowedRows = `<tr><td colspan="2" style="color: #777;"><b>Default deny:</b> everything is blocked until you allow it below.</td></tr>`
	}
	rows := ""
	for _, e := range traffic {
		status := fmt.Sprintf("%d", e.Status)
		if e.Err != "" {
			status = "ERR"
		}
		color := "#060"
		if e.Status >= 400 || e.Err != "" {
			color = "#a00"
		}
		path := e.Path
		if path == "" {
			path = "/"
		}
		rows += fmt.Sprintf(
			`<tr><td>%s</td><td>%s</td><td>%s</td><td style="color: %s;">%s</td><td>%d</td></tr>`,
			e.Time.Format("15:04:05"), e.Method, escapeHTML(e.Host+path), color, status, e.Bytes)
	}
	if rows == "" {
		rows = `<tr><td colspan="5" style="color: #777;">No traffic yet. Point the iMac's web proxy at ` + farmIP + `:3128 and browse.</td></tr>`
	}
	return fmt.Sprintf(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">
<html>
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<title>Old MacDonald's Farmhouse</title>
<style type="text/css">
body { background: #9cb2c4; font-family: Verdana, Geneva, sans-serif; font-size: 13px; color: #222; margin: 0; }
#wrap { width: 720px; margin: 24px auto; }
#header { background: #3a6ea5; border: 2px outset #6a90bd; padding: 14px 18px; }
#header h1 { margin: 0; font-size: 26px; color: #fff; text-shadow: 1px 1px 2px #001a38; }
#header p.sub { margin: 4px 0 0 0; color: #cfe0f2; font-size: 11px; }
.panel { background: #eef3f9; border: 2px outset #c6d4e4; margin-top: 12px; padding: 12px 16px; }
.panel h2 { margin: 0 0 8px 0; font-size: 15px; color: #3a6ea5; border-bottom: 1px solid #b9c9db; padding-bottom: 4px; }
a { color: #0645ad; }
a:visited { color: #3a2f8f; }
.button { background: #dce6f1; border: 2px outset #aac2dc; padding: 4px 10px; text-decoration: none; font-weight: bold; font-size: 12px; }
table.status { border-collapse: collapse; width: 100%%; font-size: 12px; }
table.status td { border: 1px inset #b9c9db; padding: 4px 8px; background: #fff; }
table.status td.k { background: #dce6f1; font-weight: bold; width: 40%%; }
#footer { margin-top: 14px; text-align: center; font-size: 10px; color: #4a5c70; }
</style>
</head>
<body>
<div id="wrap">
  <div id="header">
    <h1>Old MacDonald's Farmhouse</h1>
    <p class="sub">Gateway control panel &mdash; E-I-E-I-O</p>
  </div>

  <div class="panel">
    <h2>System Status</h2>
    <table class="status">
      <tr><td class="k">Gateway address</td><td>%s</td></tr>
      <tr><td class="k">Your address (the iMac)</td><td>%s</td></tr>
      <tr><td class="k">DNS server</td><td>Running on this box (you are pointed at it)</td></tr>
      <tr><td class="k">HTTPS proxy</td><td>Not yet built</td></tr>
      <tr><td class="k">SSH proxy</td><td>Someday</td></tr>
    </table>
  </div>

  <div class="panel">
    <h2>Root Certificate Authority</h2>
    <p>To enable HTTPS interception, download and trust our root CA on this Mac:</p>
    <p style="text-align:center;"><a class="button" href="/ca.crt">Download Root CA Certificate</a></p>
    <p style="font-size: 11px; color: #555;">Install: double-click the downloaded file &rarr; Keychain Access opens &rarr; add to the <b>System</b> keychain &rarr; open it, expand <b>Trust</b>, set to <b>Always Trust</b>.</p>
  </div>

  <div class="panel">
    <h2>Set Up the HTTPS Proxy</h2>
    <p>Route this Mac's web traffic through the farm gateway:</p>
    <ol style="font-size: 12px; line-height: 1.6;">
      <li>Apple menu &rarr; <b>System Preferences</b> &rarr; <b>Network</b></li>
      <li>Select <b>Ethernet</b> (en0) &rarr; click <b>Advanced&hellip;</b> &rarr; <b>Proxies</b> tab</li>
      <li>Check <b>Web Proxy (HTTP)</b> &mdash; set to <b>%s</b>, port <b>3128</b></li>
      <li>Check <b>Secure Web Proxy (HTTPS)</b> &mdash; set to <b>%s</b>, port <b>3128</b></li>
      <li>Click <b>OK</b>, then <b>Apply</b> (the ethernet link will bounce for a few seconds &mdash; normal)</li>
      <li>Quit Safari fully (<b>&#8984;+Q</b>) and reopen it</li>
    </ol>
    <p style="font-size: 11px; color: #555;">Test: browse any site, then reload this page &mdash; your requests should appear in the Outbound Traffic table above. If you get a certificate warning, re-check step 3 of the CA install above.</p>
  </div>

  <div class="panel">
    <h2>Outbound Traffic (latest)</h2>
    <table class="status">
      <tr><td class="k">Time</td><td class="k">Method</td><td class="k">Request</td><td class="k">Status</td><td class="k">Bytes</td></tr>
      %s
    </table>
  </div>

  <div class="panel">
    <h2>Access Control (allow list)</h2>
    <table class="status">
      %s
    </table>
    <form method="get" action="/allow" style="margin-top: 8px;">
      <input type="text" name="host" size="28" placeholder="example.com"> 
      <input type="submit" value="Allow site" style="font-family: Verdana, sans-serif; font-size: 12px;">
      <span style="font-size: 11px; color: #555;">includes subdomains &mdash; e.g. "apple.com" allows swcdn.apple.com</span>
    </form>
  </div>

  <div id="footer">
    Old MacDonald had a farm. Hey, MAC-donald!
  </div>
</div>
</body>
</html>
`, farmIP, imacIP, farmIP, farmIP, allowedRows, rows)
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}
