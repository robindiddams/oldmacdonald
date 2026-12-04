package cmd

import "fmt"

// serversPage lists registered farm servers and lets you add/remove entries
// (plain GET forms, no JavaScript).
func serversPage(servers []farmServer) string {
	rows := ""
	for _, s := range servers {
		url := fmt.Sprintf("%s:%d", s.Host, s.Port)
		path := s.Path
		if path == "" {
			path = "/"
		}
		rows += fmt.Sprintf(
			`<tr><td><b>%s</b></td><td>%s</td><td>%d</td><td>%s</td><td style="text-align: right;"><a href="/servers/remove?name=%s" style="font-size: 11px;">[remove]</a></td></tr>`,
			escapeHTML(s.Name), escapeHTML(url), s.Port, escapeHTML(path), escapeHTML(s.Name))
	}
	if rows == "" {
		rows = `<tr><td colspan="5" style="color: #777;">No servers registered yet. Add one below.</td></tr>`
	}
	return fmt.Sprintf(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">
<html>
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<title>Old MacDonald's Farm &mdash; Servers</title>
<style type="text/css">
body { background: #9cb2c4; font-family: Verdana, Geneva, sans-serif; font-size: 13px; color: #222; margin: 0; }
#wrap { width: 640px; margin: 24px auto; }
#header { background: #3a6ea5; border: 2px outset #6a90bd; padding: 14px 18px; }
#header h1 { margin: 0; font-size: 24px; color: #fff; text-shadow: 1px 1px 2px #001a38; }
#header p.sub { margin: 4px 0 0 0; color: #cfe0f2; font-size: 11px; }
.panel { background: #eef3f9; border: 2px outset #c6d4e4; margin-top: 12px; padding: 12px 16px; }
.panel h2 { margin: 0 0 8px 0; font-size: 15px; color: #3a6ea5; border-bottom: 1px solid #b9c9db; padding-bottom: 4px; }
a { color: #0645ad; }
a:visited { color: #3a2f8f; }
.button { background: #dce6f1; border: 2px outset #aac2dc; padding: 4px 10px; text-decoration: none; font-weight: bold; font-size: 12px; color: #0645ad; }
table.status { border-collapse: collapse; width: 100%%; font-size: 12px; }
table.status td, table.status th { border: 1px inset #b9c9db; padding: 4px 8px; background: #fff; text-align: left; }
table.status th { background: #dce6f1; }
#footer { margin-top: 14px; text-align: center; font-size: 10px; color: #4a5c70; }
</style>
</head>
<body>
<div id="wrap">
  <div id="header">
    <h1>Servers</h1>
    <p class="sub"><a href="/" style="color: #cfe0f2;">&larr; back to the portal</a></p>
  </div>

  <div class="panel">
    <h2>Registered Servers</h2>
    <table class="status">
      <tr><th>Name</th><th>Address</th><th>Port</th><th>Path</th><th></th></tr>
      %s
    </table>
    <form method="get" action="/servers/add" style="margin-top: 10px;">
      <input type="text" name="name" size="12" placeholder="name">
      <input type="text" name="host" size="14" placeholder="host (10.0.0.1)">
      <input type="text" name="port" size="5" placeholder="port (21)">
      <input type="text" name="path" size="14" placeholder="path (optional)">
      <input type="submit" value="Add server" style="font-family: Verdana, sans-serif; font-size: 12px;">
    </form>
  </div>

  <div class="panel">
    <h2>Connecting to the FTP Server</h2>
    <p style="font-size: 12px; line-height: 1.6;">If the gateway runs an anonymous FTP server, it is available at <b>%s:21</b> (no password &mdash; log in as <b>anonymous</b>, any password). Files land in the public drop box.</p>
    <p style="font-size: 11px; color: #555;">From this Mac: Finder's <i>Connect to Server</i> (ftp://) is <b>read-only</b>. To upload, open <b>Terminal</b> and use the <b>ftp</b> command; to download, drag files out of the Finder window.</p>
  </div>

  <div id="footer">
    Old MacDonald gatekeeper gateway
  </div>
</div>
</body>
</html>`, rows, farmIP)
}
