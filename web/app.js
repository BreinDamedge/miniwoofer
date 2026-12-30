// needs some more cleanup and modificatoin but it's like sorta usable now

let currentPageName = null; // probably used for keeping state
var filesAddedSinceLastSave = false;




// so this starts the wasm but I should google what this does/how it works
async function initWasm() {
  const go = new Go(); // this is an instance of the go runtime environment
  const result = await WebAssembly.instantiateStreaming(
    fetch("./main.wasm"),
    go.importObject
  );
  go.run(result.instance); // I guess yeah this sure does just start the wasm program.
}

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

// this does seem to be the "link rerouting" but it's just stripping the url
// this will be replaced with logic for file <-> url routing n stuff
function resolveTargetName(fromPageName, rawHref) { // I think this is going to become irrelevant but you could rewrite this to just strip the "corpus/" path off.
  if (!rawHref || rawHref.startsWith("#")) return null;
  if (/^[a-zA-Z][a-zA-Z\d+\-.]*:/.test(rawHref)) {
    return null;
  }

  // Normalize relative paths against a dummy base so "./page2.html" -> "page2.html"
  const baseDir = fromPageName.includes("/")
    ? fromPageName.slice(0, fromPageName.lastIndexOf("/") + 1)
    : "";
  const resolved = new URL(rawHref, `https://local.invalid/${baseDir}`);
  const candidate = resolved.pathname.replace(/^\/+/, "");

  // Fallback: match by basename if user selected files individually without folder paths
  const baseName = candidate.split("/").pop();
  console.log("basename was:", baseName);
  console.log("candidate was:", candidate);
  return candidate;
}

// so if I understand this right what it does is when you click on an anchor tag
// with a link in it, it intercepts the default behavior of opening that link to
// instead load the content of a webpage into a buffer and then into the iframe
// for rendering.
function attachLinkInterceptor(doc, pageName) {
  doc.addEventListener("click", (event) => {
    const anchor = event.target.closest("a[href]");
    if (!anchor) return;

    const href = anchor.getAttribute("href");
    const targetName = resolveTargetName(pageName, href);
    // target name is non-null when you have a doc in corpus
    // otherwiser it'll just open the link.
    console.log("intercepting: ", targetName)
    if (targetName) { 
      // now, this needs to catch if openPage fails (because you don't have a
      // local copy of the linked resource), and if it does it should fall back
      // to default behavior.
      event.preventDefault();
      openPage(targetName);
    }
    anchor.target = "_top" // sets the link to behave as a link before click resolves.
  });
}


// this one pulls the data and puts it in the view (which is the iframe sandbox)
// it loads the file content from the map. This should instead trigger a file
// read / parse all that, to load it from disk to avoid holding all corpus
// data in memory.
async function openPage(pageName) {
  var response;
  if (pageName.slice(-4) != ".mht") {
    response = await window.goGetFileContent(pageName);
  } else {
    response = await window.goGetMhtAsHtml(pageName);
  }
  const html = String(response)
  if (html === undefined) {
    console.log(`File not found in loaded set: ${pageName}`);
    return;
  }

  currentPageName = pageName;

  // set viewer as root element of body
  expandViewer();

  viewer.onload = () => {
    if (viewer.contentDocument) {
      attachLinkInterceptor(viewer.contentDocument, pageName);
    }
  };
  viewer.srcdoc = html;
}

function waitForEvent(target, eventName) {
  return new Promise((resolve) => {
    target.addEventListener(eventName, resolve, { once: true });
  });
}

// function should load tutorial info in the page iframe renderer
async function displayHelpMsg() {
  const response = await fetch("./TutorialInfo.html")
  if (!response.ok) {
    throw new Error(`HTTP error! Status: ${response.status}`);
  }
  await expandViewer();
  viewer.srcdoc = await response.text();
}

async function expandViewer() {
  // assume the viewer is set up but if it's not, wait for the event that tells you it's setup
  try {
    viewer.classList.add('full-screen')
  } catch (error) {
    // don't mess with the viewer element until it exists
    const _ = await waitForEvent(document, "viewerReady")
    viewer.classList.add('full-screen')
  }

  document.body.replaceChildren(viewer);
}

async function removeViewer() {
  viewer.classList.remove('full-screen')
}

async function search() {
  // get query from search box
  const query = document.getElementById("search-box").value;

  // pass it to search function
  const results = await goSearch(query)

  // render results from search function
  resultsList.innerHTML = "";
  if (results.length == 0) {
      const li = document.createElement("li");
      const text = document.createElement("p");
      text.textContent = "no results";
      li.appendChild(text);
      resultsList.appendChild(li);
  } else {
    for (const [id, title] of results) { // get a list of file names dynamically from the filesystem
      const li = document.createElement("li");
      const lab = document.createElement("label");
      lab.textContent = title;
      lab.classList.add("link-button")
      lab.addEventListener("click", () => openPage(id));
      li.appendChild(lab);
      resultsList.appendChild(li);
    }
  }
}

// search:
async function renderResults() {
  resultsList.innerHTML = "";
  if (typeof window.goListCorpus === "function") {
    const files = await window.goListCorpus();
    if (files.length == 0) {
        const li = document.createElement("li");
        const text = document.createElement("p");
        text.textContent = "no results";
        li.appendChild(text);
        resultsList.appendChild(li);
    } else {
      for (const name of files) { // get a list of file names dynamically from the filesystem
        const li = document.createElement("li");
        const lab = document.createElement("label");
        lab.textContent = name;
        lab.classList.add("link-button")
        lab.addEventListener("click", () => openPage(name));
        li.appendChild(lab);
        resultsList.appendChild(li);
      }
    }
    
  }
}



function printToTheConsole() {
  window.goPrint()
}


// Code that sets up the page
async function loadMainPage() {
  console.log("setting main page")
  // load content
  const response = await fetch('/landingPage.html');

  if (!response.ok) {
    throw new Error(`http error: ${response.status}`);
  }

  const textData = await response.text();
  document.body.innerHTML = textData;
  initEventListenersAndObjects()

  // change the header if you're on localhost
  if (isLocalhost) {
    const headerElement = document.getElementById("page-header");
    headerElement.textContent = "miniwoofer (dev)"
    document.title = "miniwoofer (dev)"

  }
}

function initEventListenersAndObjects() {
  // grab elements
  fileInput = document.getElementById("file-input");
  searchBtn = document.getElementById("search-btn");
  deleteCorpusBtn = document.getElementById("delete-all-btn");
  resultsList = document.getElementById("results");
  helpBtn = document.getElementById("help-btn");
  exportBtn = document.getElementById('export-btn');
  // rebind event listeners since the document elements got remade
  fileInput.addEventListener("change", async (event) => {
    // TODO: find a way to parallelize this loop
    for (const file of event.target.files) {
      const text = await file.text();
      if (typeof window.goIngestFile === "function") {
        window.goIngestFile(file.name, text);
        filesAddedSinceLastSave = true;
      }
    }
    SaveMetaData()

    resultsList.innerHTML = "";
  });

  searchBtn.addEventListener("click", () => {
    // search();
    renderResults();
  });

  deleteCorpusBtn.addEventListener("click", () => {
    window.goKillCorpus();
  });

  helpBtn.addEventListener("click", async () => {
    console.log("clicked");
    await displayHelpMsg(); // function should load tutorial info in the page iframe renderer
    console.log("done");
  });

  exportBtn.addEventListener('click', async () => {
    const stream = window.goGetCorpusZipStream();

    const timestamp = new Date().toISOString().slice(0, 19).replace('T', '_').replace(/:/g, '-');
    const fileName = `mwArchive-${timestamp}.zip`;

    // prompt user for save location & pipe chunks from bridge straight to disk (lower ram overhead (like none) on chromium browsers)
    if (window.showSaveFilePicker) {
      const fileHandle = await window.showSaveFilePicker({
        suggestedName: fileName,
      });
      const writable = await fileHandle.createWritable();
      await stream.pipeTo(writable); // connects Go io.Writer to host disk
    } else {
      // fallback to response writing to blob for Firefox/Safari
      const blob = await new Response(stream).blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = fileName;
      a.click();
      URL.revokeObjectURL(url);
    }
  });

  viewer = document.createElement("iframe");
  viewer.id = "viewer";
  // WARN: allow scripts is an attack surface so be aware. Consider removing same-origin, adding allow scripts and inject js into the html when minimhtml parses the page
  viewer.sandbox = 'allow-top-navigation allow-same-origin'; 
  // fire event that the viewer is ready
  document.dispatchEvent(viewerReadyEvent);
}
var fileInput;
var searchBtn;
var deleteCorpusBtn;
var resultsList;
var viewer;
var helpBtn;
var exportBtn;
loadMainPage();
// for page refocus
const root = document.documentElement;
root.setAttribute('tabindex', '-1');


// Event binds that aren't bound to dom elements below here
// go back to normal on escape click (requires page root has focus, so doing something to trigger focus on the iframe breaks this)
window.addEventListener("keydown", (event) => {
  if (event.key == "Escape") {
    loadMainPage();
  }
  if (event.key == "Enter") {
    search();
  }

});

// I'm sorry (fixes unfocus issue when opening a link held inside of an iframe)
const refocusInterval = setInterval(() => {
  if (document.activeElement.id  == "viewer") {
    root.focus();
  }
}, 1000);

// WARN: don't do this bc it's a bandaid. the index seems to not be saving completely right so I'll just do it more than once
// TODO: make this an event that triggers after the index is changed and a time window has passed without it changing any more.
const resaveInvertedIndexInterval = setInterval(() => {
  SaveMetaData()
}, 1000);



// oo you have error handling!?!?! that's awesome!
initWasm().catch((err) => {
  console.error("Failed to load Wasm:", err);
  console.log("Error initializing Wasm (see console)");
});

async function SaveMetaData() {
  // only save if you've added files
  if (filesAddedSinceLastSave) {
    if ("success" == await window.goSaveMeta() ) {
      console.log("metadata saved.")
    } else {
      console.log("error saving metadata")
    }

    filesAddedSinceLastSave = false
  }
}

window.addEventListener('visibilitychange', async (event) => {
  SaveMetaData()
});


// service worker for pwa install
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/pwaInstallServiceWorker.js');
  });
}

// used to change the page title/header so you can tell if you're on a dev version on your machine more clearly
const isLocalhost = Boolean(
  window.location.hostname === 'localhost' ||
  window.location.hostname === '127.0.0.1' ||
  window.location.hostname === '[::1]'
);




// open the help page if it's first visit ever
const notMyFirstRodeo = localStorage.getItem('notMyFirstRodeo');
if (notMyFirstRodeo == null) {
  displayHelpMsg()
  localStorage.setItem("notMyFirstRodeo", "true")
}

const viewerReadyEvent = new CustomEvent('viewerReady', {});
