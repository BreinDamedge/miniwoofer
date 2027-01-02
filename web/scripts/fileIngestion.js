// main chunk for ingesting files

var filesAddedSinceLastSave = false;

// EXTENTION FILE INGESTION START =========================================================================
const EXT_ID = "bfhnpmofofcinffegfncmfpacofbpopf"
// NOTE: consider loading ^this from a config file that can be changed through the UI.

function ext(msg) {
  return new Promise(resolve => {
    if (!globalThis.chrome?.runtime?.sendMessage) return resolve(null);
    try {
      chrome.runtime.sendMessage(EXT_ID, msg, r => {
        void chrome.runtime.lastError;           // ignore "extension not installed"
        resolve(r ?? null);
      });
    } catch { resolve(null); }
  });
}


async function drainFromExtension() {
  // grab the queue of files
  const res = await ext({ type: 'TAKE_PENDING' });

  // quit if there's nothing
  if (!res?.files?.length) return;

  const done = [];
  for (const f of res.files) {
    // new: skip malformed entries instead of writing junk
    if (typeof f?.path !== 'string' || typeof f?.content !== 'string') {
      console.warn('Skipping malformed queue entry', f);
      console.warn(typeof f?.path, typeof f?.content);
      continue;
    }
    await goIngestFile(f.path, f.content);
    done.push(f.path);
    filesAddedSinceLastSave = true;
  }

  await ext({ type: 'ACK', paths: done });
  if (new URLSearchParams(location.search).has('drain')) window.close();

  SaveMetaData()
}



drainFromExtension();
document.addEventListener('visibilitychange', () => {
  if (!document.hidden){
    drainFromExtension();
  }
});
// EXTENTION FILE INGESTION END ===========================================================================

