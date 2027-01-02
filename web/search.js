// javascript used uniquely on the main search page

async function openDocument(id) {
  // switch the page to the viewer with the id as the query parameter
  const url = new URL(window.location.href);
  url.pathname = `${url.pathname.replace(/\/$/, '')}/viewer`;
  url.searchParams.set('id', id);
  window.location.href = url.toString();
}

async function search() {
  // get query from search box
  const query = document.getElementById("search-box").value;

  // pass it to search function
  const results = await goSearch(query)

  // render results from search function
  const resultsList = document.getElementById("results");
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
      lab.addEventListener("click", () => openDocument(id));
      li.appendChild(lab);
      resultsList.appendChild(li);
    }
  }
}


// Event binds that aren't bound to dom elements below here
// go back to normal on escape click (requires page root has focus, so doing something to trigger focus on the iframe breaks this)
window.addEventListener("keydown", (event) => {
  if (event.key == "Enter") {
    search();
  }
});


async function initWasm() {
  const go = new Go(); // this is an instance of the go runtime environment
  const result = await WebAssembly.instantiateStreaming(
    fetch("./main.wasm"),
    go.importObject
  );
  go.run(result.instance); // I guess yeah this sure does just start the wasm program.
}
initWasm().catch((err) => {
  console.error("Failed to load Wasm:", err);
  console.log("Error initializing Wasm (see console)");
});

