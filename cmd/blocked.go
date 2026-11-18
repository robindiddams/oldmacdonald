package cmd

import "fmt"

func blockedPage(host string) string {
	return fmt.Sprintf(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">
<html>
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<title>Blocked - Old MacDonald's Farmhouse</title>
<style type="text/css">
body { background: #9cb2c4; font-family: Verdana, Geneva, sans-serif; font-size: 13px; color: #222; margin: 0; }
#wrap { width: 560px; margin: 48px auto; }
#header { background: #a03a3a; border: 2px outset #c46a6a; padding: 14px 18px; }
#header h1 { margin: 0; font-size: 22px; color: #fff; }
.panel { background: #eef3f9; border: 2px outset #c6d4e4; margin-top: 12px; padding: 12px 16px; }
a { color: #0645ad; }
</style>
</head>
<body>
<div id="wrap">
  <div id="header">
    <h1>Blocked at the fence</h1>
  </div>
  <div class="panel">
    <p><b>%s</b> is not on the farm's allow list.</p>
    <p>The request never left the property. To let it through, add an exception on the <a href="http://oldmacdonald/">farmhouse control panel</a>.</p>
  </div>
</div>
</body>
</html>
`, escapeHTML(host))
}
