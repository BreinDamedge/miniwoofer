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

function blobToBase64(blob) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onloadend = () => {
      if (reader.error) return reject(reader.error);
      resolve(reader.result.split(",")[1]);
    };
    reader.readAsDataURL(blob);
  });
}

var background = {
  "port": null,
  "message": {},
  "receive": function (id, callback) {
    if (id) {
      background.message[id] = callback;
    }
  },
  "connect": function (port) {
    chrome.runtime.onMessage.addListener(background.listener); 
   
    if (port) {
      background.port = port;
      background.port.onMessage.addListener(background.listener);
      background.port.onDisconnect.addListener(function () {
        background.port = null;
      });
    }
  },
  "send": function (id, data) {
    if (id) {
      if (background.port) {
        if (background.port.name !== "webapp") {
          chrome.runtime.sendMessage({
            "method": id,
            "data": data,
            "path": "interface-to-background"
          }, function () {
            return chrome.runtime.lastError;
          });
        }
      }
    }
  },
  "post": function (id, data) {
    if (id) {
      if (background.port) {
        background.port.postMessage({
          "method": id,
          "data": data,
          "port": background.port.name,
          "path": "interface-to-background"
        });
      }
    }
  },
  "listener": function (e) {
    if (e) {
      for (var id in background.message) {
        if (background.message[id]) {
          if ((typeof background.message[id]) === "function") {
            if (e.path === "background-to-interface") {
              if (e.method === id) {
                background.message[id](e.data);
              }
            }
          }
        }
      }
    }
  }
};

var config = {
  "error": function () {
    return chrome.runtime.lastError;
  },
  "port": {
    "name": '',
    "connect": function () {
      config.port.name = "win";
      document.documentElement.setAttribute("context", config.port.name);
      background.connect(chrome.runtime.connect({"name": config.port.name}));
    }
  },
  "load": function () {
    window.setTimeout(function () {
      background.send("load");
    }, 500);
   
    window.removeEventListener("load", config.load, false);
  },
  "capture": {
    "page": function (details, callback) {
      chrome.pageCapture.saveAsMHTML(details, function (e) {
        if (callback) callback(e);
      });
    }
  },
  "file": {
    "size": function (s) {
      if (s) {
        if (s >= Math.pow(2, 30)) {return (s / Math.pow(2, 30)).toFixed(1) + " GB"};
        if (s >= Math.pow(2, 20)) {return (s / Math.pow(2, 20)).toFixed(1) + " MB"};
        if (s >= Math.pow(2, 10)) {return (s / Math.pow(2, 10)).toFixed(1) + " KB"};
        return s + " B";
      } else {
        return '';
      }
    }
  },
  "downloads": {
    "id": null,
    "start": function (options, callback) {
      chrome.downloads.download(options, function (e) {
        if (callback) callback(e);
      });
    },
    "on": {
      "changed": async function (callback) {
        chrome.downloads.onChanged.addListener(async function (e) {
          callback(e);
        });
      }
    }
  },
  "end": async function (e) {
    if (e) {
      if (e.id) {
        if (e.id === config.downloads.id) {
          if (e.state) {
            if (e.state.current) {
              if (e.state.current === "complete") {                
                var svg = document.querySelector(".loader");
                svg.style.display = "none";

                // here now that the data is captured, enqueue the data
              }
            }
          }
        }
      }
    }
  },
  "start": async function (e) {
    if (!e) return;
    const info = document.querySelector(".info");

    try {
      info.textContent = "Capturing active tab...";

      const blob = await new Promise((resolve, reject) => {
        config.capture.page({ tabId: e.tab.id }, (result) => {
          // must check lastError synchronously, inside the callback
          if (chrome.runtime.lastError) return reject(new Error(chrome.runtime.lastError.message));
          if (!result) return reject(new Error("No MHTML returned"));
          resolve(result);
        });
      });

      const pageUrl = new URL(e.url ?? e.tab.url);
      const filename = pageUrl.hostname.replace(/^www\./, "") + "-" + Date.now() + ".mht";

      info.textContent = `Captured ${config.file.size(blob.size)}, sending...`;

      const blob_data = await blob.text();
      await enqueue([{ path: filename, content: blob_data }]);

      info.textContent = "Save as MHT is completed! - File size " + config.file.size(blob.size);
    } catch (err) {
      console.error(err);
      info.textContent = "Error: " + err.message;
    }
  }
};

config.port.connect();

config.downloads.on.changed(config.end);
background.receive("start", config.start);
window.addEventListener("load", config.load, false);
