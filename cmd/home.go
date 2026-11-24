package cmd

// homePage is the farm portal: links to everything, no JS, no emoji.
func homePage() string {
	return `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">
<html>
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8">
<title>Old MacDonald's Farm</title>
<style type="text/css">
body { background: #9cb2c4; font-family: Verdana, Geneva, sans-serif; font-size: 13px; color: #222; margin: 0; }
#wrap { width: 640px; margin: 32px auto; }
#header { background: #3a6ea5; border: 2px outset #6a90bd; padding: 16px 18px; }
#header h1 { margin: 0; font-size: 28px; color: #fff; text-shadow: 1px 1px 2px #001a38; }
#header p.sub { margin: 4px 0 0 0; color: #cfe0f2; font-size: 11px; }
.cards { margin-top: 14px; }
.cards table { border-collapse: separate; border-spacing: 12px; width: 100%; }
.card { background: #eef3f9; border: 2px outset #c6d4e4; padding: 14px 16px; width: 45%; vertical-align: top; }
.card h2 { margin: 0 0 6px 0; font-size: 15px; color: #3a6ea5; }
.card p { margin: 0 0 8px 0; font-size: 11px; color: #555; line-height: 1.5; }
a { color: #0645ad; }
a:visited { color: #3a2f8f; }
.button { background: #dce6f1; border: 2px outset #aac2dc; padding: 4px 10px; text-decoration: none; font-weight: bold; font-size: 12px; color: #0645ad; }
.button:active { border-style: inset; }
/* CSS server rack icon: three units with LED + drive slots */
.rack { display: inline-block; vertical-align: middle; margin-right: 10px; }
.rack .unit { width: 58px; height: 15px; background: #2e2e2e; border: 2px outset #6a6a6a; margin-bottom: 3px; overflow: hidden; }
.rack .led { display: inline-block; width: 5px; height: 5px; background: #6fca4a; margin: 5px 0 0 4px; vertical-align: top; }
.rack .slot { display: inline-block; width: 22px; height: 6px; background: #111; border: 1px inset #4a4a4a; margin: 3px 0 0 6px; vertical-align: top; }
.rack .slot.short { width: 12px; }
#footer { margin-top: 16px; text-align: center; font-size: 10px; color: #4a5c70; }
</style>
</head>
<body>
<div id="wrap">
  <div id="header">
    <h1>Old MacDonald's Farm</h1>
    <p class="sub">Gateway portal &mdash; E-I-E-I-O</p>
  </div>

  <div class="cards">
  <table><tr>

    <td class="card">
      <h2><span class="rack"><span class="unit"><span class="led"></span><span class="slot"></span><span class="slot short"></span></span><span class="unit"><span class="led"></span><span class="slot"></span><span class="slot short"></span></span><span class="unit"><span class="led"></span><span class="slot"></span><span class="slot short"></span></span></span> Servers</h2>
      <p>Registered farm services: file servers and friends. Currently: the anonymous FTP barn.</p>
      <p><a class="button" href="/servers">Go to Servers</a></p>
    </td>

    <td class="card">
      <h2>Config Panel</h2>
      <p>The farmhouse control panel: fence allow list, outbound traffic log, CA certificate and proxy setup.</p>
      <p><a class="button" href="/config">Go to Config</a></p>
    </td>

  </tr></table>
  </div>

  <div id="footer">
    Old MacDonald had a farm. Hey, MAC-donald!
  </div>
</div>
</body>
</html>`
}