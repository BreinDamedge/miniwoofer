// code for miniwoofer page capture extension.
// This is currently a dummy to make sure the extension can provide data to the
// app when the app asks for it, but this will be adapted to grab mhtml dumps
// of pages to archive instead of just dumping a number.

const APP_URL = 'http://localhost:8080/?drain=1';


async function enqueue(files) { // files: [{path, data: base64}]  // so this adds to the pending files
  const { pending = [] } = await chrome.storage.local.get('pending');
  await chrome.storage.local.set({ pending: pending.concat(files) });
  await ensureAppOpen();
}

async function ensureAppOpen() {
  const tabs = await chrome.tabs.query({ url: 'http://localhost/*'});
  if (tabs.length) return;                       // app will pick it up on focus/poll
  const tab = await chrome.tabs.create({ url: APP_URL, active: false });
}

chrome.runtime.onMessageExternal.addListener((msg, sender, sendResponse) => {
  (async () => {
    if (msg.type === 'PING') return sendResponse({ ok: true });
    if (msg.type === 'TAKE_PENDING') {
      const { pending = [] } = await chrome.storage.local.get('pending');
      sendResponse({ files: pending }); // sends all of em instead of just the next one
    }
    if (msg.type === 'ACK') {                    // only delete after the app confirms the write
      const { pending = [] } = await chrome.storage.local.get('pending');
      const done = new Set(msg.paths);
      await chrome.storage.local.set({ pending: pending.filter(f => !done.has(f.path)) });
      sendResponse({ ok: true });
    }
  })();
  return true; // async response
});

// actual enqueue trigger (dummy for now with a timestamp and random data)
chrome.action.onClicked.addListener(async () => {
  const path = `${new Date().toISOString().replace(/[:.]/g, '-')}.txt`;
  const content = String(Math.random());
  console.log('Enqueuing', path, content);
  await enqueue([{ path, content }]);
});
