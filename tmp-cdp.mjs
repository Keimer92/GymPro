// Scratch CDP driver for the GymPro WebView2 (listens on [::1]:9222).
// usage: node tmp-cdp.mjs eval "<js expression>" | node tmp-cdp.mjs shot <file.png>
const BASE = `http://${process.env.CDP_HOST || '[::1]'}:${process.env.CDP_PORT || '9222'}`;

async function target() {
  const res = await fetch(`${BASE}/json/list`);
  const list = await res.json();
  const t = list.find((x) => x.type === 'page');
  if (!t) throw new Error('no page target');
  return t;
}

function connect(url) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(url);
    ws.onerror = (e) => reject(new Error('ws error ' + (e.message || '')));
    ws.onopen = () => resolve(ws);
  });
}

let seq = 0;
function send(ws, method, params = {}) {
  const id = ++seq;
  return new Promise((resolve, reject) => {
    const onmsg = (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id !== id) return;
      ws.removeEventListener('message', onmsg);
      if (msg.error) reject(new Error(JSON.stringify(msg.error)));
      else resolve(msg.result);
    };
    ws.addEventListener('message', onmsg);
    ws.send(JSON.stringify({ id, method, params }));
  });
}

async function main() {
  const mode = process.argv[2];
  const t = await target();
  const ws = await connect(t.webSocketDebuggerUrl);
  try {
    if (mode === 'eval' || mode === 'evalfile') {
      const expression = mode === 'evalfile'
        ? (await import('node:fs')).readFileSync(process.argv[3], 'utf8')
        : process.argv[3];
      const r = await send(ws, 'Runtime.evaluate', {
        expression,
        returnByValue: true,
        awaitPromise: true,
      });
      console.log(JSON.stringify(r.exceptionDetails?.exception?.description ?? r.result?.value, null, 2));
    } else if (mode === 'shot') {
      const r = await send(ws, 'Page.captureScreenshot', { format: 'png' });
      const fs = await import('node:fs');
      fs.writeFileSync(process.argv[3], Buffer.from(r.data, 'base64'));
      console.log('saved ' + process.argv[3] + ' (' + r.data.length + ' b64)');
    } else {
      console.log(t.url + ' :: ' + t.title);
    }
  } finally {
    ws.close();
  }
}
main().catch((e) => { console.error('ERR', e.message); process.exit(1); });
