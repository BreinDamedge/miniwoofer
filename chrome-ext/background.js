// code for miniwoofer page capture extension.
// This is currently a dummy to make sure the extension can provide data to the
// app when the app asks for it, but this will be adapted to grab mhtml dumps
// of pages to archive instead of just dumping a number.


// code for dequeuing files from the download queue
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


// mht grabbing stuff
importScripts("lib/config.js");
importScripts("lib/chrome.js");
importScripts("lib/runtime.js");
importScripts("lib/common.js");
