const APP_URL = 'https://miniwoofer.app/?drain=1';
const APP_MATCH = 'https://miniwoofer.app/*';

async function enqueue(files) {
  const { pending = [] } = await chrome.storage.local.get('pending');
  await chrome.storage.local.set({ pending: pending.concat(files) });
  await ensureAppOpen();
}

let opening = null;
async function ensureAppOpen() {
  if (opening) return opening;
  opening = (async () => {
    const tabs = await chrome.tabs.query({ url: APP_MATCH });
    if (!tabs.length) await chrome.tabs.create({ url: APP_URL, active: false });
  })().finally(() => { opening = null; });
  return opening;
}

// toolbar click: capture + enqueue (instead of the whole thing that the example extension was doing)
chrome.action.onClicked.addListener(async (tab) => {
  try {
    // change the icon to show it's loading
    await chrome.action.setBadgeText({ text: '…' });

    // download the page
    const blob = await chrome.pageCapture.saveAsMHTML({ tabId: tab.id }); // my goat
    if (!blob) throw new Error('No MHTML returned');

    // enqueue it
    const host = new URL(tab.url).hostname.replace(/^www\./, ''); // the path is getting thrown away by ingestion atm but grab it anyway
    const path = `${Date.now()}.mht`;
    await enqueue([{ path, content: await blob.text() }]);

    // change the icon to show it's done
    await chrome.action.setBadgeBackgroundColor({ color: '#2e7d32' });
    await chrome.action.setBadgeText({ text: '✓' });
  } catch (err) {
    // change the icon if something broke
    console.error(err);
    await chrome.action.setBadgeBackgroundColor({ color: '#c62828' });
    await chrome.action.setBadgeText({ text: '!' });
  }

  // revert the icon to normal
  setTimeout(() => chrome.action.setBadgeText({ text: '' }), 2000);
});

// app <-> extension messaging from before
chrome.runtime.onMessageExternal.addListener((msg, sender, sendResponse) => {
  (async () => {
    try {
      if (msg.type === 'PING') return sendResponse({ ok: true });
      if (msg.type === 'TAKE_PENDING') {
        const { pending = [] } = await chrome.storage.local.get('pending');
        return sendResponse({ ok: true, files: pending });
      }
      if (msg.type === 'ACK') {
        const { pending = [] } = await chrome.storage.local.get('pending');
        const done = new Set(msg.paths);
        await chrome.storage.local.set({
          pending: pending.filter(f => !done.has(f.path)),
        });
        return sendResponse({ ok: true });
      }
      sendResponse({ ok: false, error: 'unknown message type' });
    } catch (err) {
      console.error(err);
      sendResponse({ ok: false, error: String(err) });
    }
  })();
  return true;
});
