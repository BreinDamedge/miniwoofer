//go:build js && wasm

package main

import (
	"bytes"
	"fmt"
	"log"
	"mime"
	"regexp" // for query stemming
	"strings"
	"syscall/js"

	"github.com/breindamedge/minimhtml"

	"miniwoofer/fileio"
	"miniwoofer/impl"
	"miniwoofer/miniparsing"
)

var FileSystem = fileio.MWFS{}
var FileId2Title = map[string]string{}
var Location2FileIds = map[string][]string{}
var InvertedIndex *impl.Bm25

func extFromFileName(filename string) string {
	labelParts := strings.Split(filename, ".")
	var ext string
	if len(labelParts) == 0 {
		ext = "txt"
	} else {
		ext = labelParts[len(labelParts)-1]
		switch ext {
		case "txt":
		case "mht":
		case "pdf":
		case "md":
		default:
			// unsupported file extension, dump as text
			fmt.Println("Unuspported file extension")
			ext = "txt"
		}
	}
	return "." + ext
}

func IngestFileJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		// what is a handler?
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			// so we start the evil blocking function in a goroutine
			go func() {
				if len(args) < 2 {
					reject.Invoke(js.Global().Get("Error").New(fmt.Errorf("IngestFile recieved %d arguments, expected >= 2.\n", len(args))))
				}
				ext := extFromFileName(args[0].String())
				name := FileSystem.NewName() + ext
				content := args[1].String()
				err := FileSystem.WriteDocument(name, content)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				// start goroutine here that parses the new file.
				go ParseNewFile(name)
				resolve.Invoke()
			}()

			return nil
		})

		// since the js.Funcof is an async function we need to return a promise (which i guess is
		// a js.Func type still)
		return js.Global().Get("Promise").New(handler)
	})
}

func ParseNewFile(filename string) error {
	fmt.Println("Parsing:", filename)
	// figure out the type of file from extension
	ext := extFromFileName(filename) // NOTE: you can use this to index into a map of file handlers like before but rn we're assuming mhtml
	mime_type := mime.TypeByExtension(ext)
	handler, ok := miniparsing.FileHandlers[mime_type]
	if !ok {
		fmt.Printf("not ok while parsing '%s'\n", filename)
		fmt.Printf("mime type was: '%s'\n", mime_type)
		fmt.Printf("ext was: '%s'\n", ext)
		return nil
	}

	// load the file from disk (using hackpad functions)
	data, err := FileSystem.ReadDocument(filename)
	if err != nil {
		fmt.Println(err)
		log.Fatal(err)
		return err
	}

	// extract title and add it to FileId -> Title map (this should go back to being metadb but I'll do that in a bit)
	title, err := handler.ExtractTitle(bytes.NewReader(data))
	if err != nil {
		fmt.Println("ExtractTile() failed while parsing:", filename)
		log.Fatal(err)
	}

	//log
	FileId2Title[filename] = title
	fmt.Println(filename, "->", title)

	// get it's keywords & update the forward & inverted index
	tokens, err := handler.Tokenize(bytes.NewReader(data))
	if err := InvertedIndex.Append(filename, tokens); err != nil {
		fmt.Println("InvertedIndex append failed while parsing:", filename)
		log.Fatal(err)
	}

	// get it's location & update the Location -> FileId map
	// ...

	return nil
}

func search(query string) ([]string, []string, error) {
	// stem query
	re := regexp.MustCompile(`((?:".*?" *)|(?:(?:\S+? +)))`)
	search_terms := []string{}
	for _, match := range re.FindAllStringSubmatch(query+" ", -1) {
		if len(match) > 1 {
			search_terms = append(search_terms, strings.Trim(strings.ToLower(match[1]), ` "`))
		}
	}

	// do search
	results, err := InvertedIndex.Search(search_terms)
	if err != nil {
		fmt.Println("error during search:", err)
		return []string{}, []string{}, err
	}

	// return list of ids
	ids := []string{}
	titles := []string{}
	for _, res := range results {
		ids = append(ids, res.Id)
		title, ok := FileId2Title[res.Id]
		if !ok {
			title = res.Id
		}
		titles = append(titles, title)
	}

	return ids, titles, nil
}

func SearchJS() js.Func {
	// so you have to wrap it in it's own javascript function and make that
	// function return a promise bc this thing is async
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		// what is a handler?
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			// so we start the evil blocking function in a goroutine
			go func() {
				query := args[0].String()
				ids, titles, err := search(query)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				} else {
					// convert to js values
					arr := js.Global().Get("Array").New(len(ids))
					for i, id := range ids {
						pair := js.Global().Get("Array").New(2)
						pair.SetIndex(0, id)
						pair.SetIndex(1, titles[i])
						arr.SetIndex(i, pair)
					}
					resolve.Invoke(arr)
				}

			}()

			return nil
		})

		return js.Global().Get("Promise").New(handler)
	})
}

func ListCorpus(this js.Value, args []js.Value) any {
	filepaths, err := FileSystem.ListCorpus() // <- this line! if I comment it out then there's no deadlock
	if err != nil {
		log.Fatal("Listing Files Failed:", err)
	}
	jsPaths := js.Global().Get("Array").New()
	for _, v := range filepaths {
		jsPaths.Call("push", v)
	}
	return []any{}
}

// kill me now (bit of an over reaction past jacob, you've got this)
func ListCorpusJS(mwfs *fileio.MWFS) js.Func {
	// so you have to wrap it in it's own javascript function and make that
	// function return a promise bc this thing is async
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		// what is a handler?
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			// so we start the evil blocking function in a goroutine
			go func() {
				files, err := mwfs.ListCorpus()
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}

				arr := js.Global().Get("Array").New(len(files))
				for i, f := range files {
					arr.SetIndex(i, f)
				}
				resolve.Invoke(arr)
			}()

			return nil
		})

		// since the js.Funcof is an async function we need to return a promise (which i guess is
		// a js.Func type still)
		return js.Global().Get("Promise").New(handler)
	})
}

// now let's make the readfile async as well
func GetFileContentJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			go func() { //returns a string
				filename := args[0].String()
				data, err := FileSystem.ReadDocument(filename)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}
				content := string(data)

				resolve.Invoke(js.ValueOf(content))
			}()

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})
}

// WARN: if you delete the corpus the metadata in memory isn't nuked and then if you do something to trigger a metadata save before you refresh the page it'll dump stale indexes and stuff to disk.
func KillCorpusJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]

			go func() { //returns a string
				mwfs.KILL_THE_WHOLE_FILESYSTEM_BE_REALLY_SURE_IF_YOU_CALL_THIS()
				// then reinitialize the corpus
				mwfs.Init()
				resolve.Invoke()
			}()

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})
}

func SaveMetadataJS(mwfs *fileio.MWFS, invIndx **impl.Bm25) js.Func { // NOTE: uses double pointer bc sometimes the value moves ig.
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			go func() {
				invIndxData, err := (*invIndx).DumpJsonData()
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}
				if err := mwfs.WriteIndexData(string(invIndxData)); err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}
				if err := FileSystem.SaveId2Title(FileId2Title); err != nil { // TODO: shouldn't that be mwfs?
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}
				resolve.Invoke("success")
			}()

			// also marshal and save the file_id -> title map

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})

}

func Mht2HtmlJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]
			reject := pArgs[1]

			go func() { //returns a string
				filename := args[0].String()
				data, err := FileSystem.ReadDocument(filename)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}

				content, err := minimhtml.BuffMht2Html(data)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
				}

				resolve.Invoke(js.ValueOf(content))
			}()

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})
}

// jsStreamWriter implements io.Writer by enqueueing chunks into a JS ReadableStream
type jsStreamWriter struct {
	controller js.Value
}

func (w *jsStreamWriter) Write(chunkData []byte) (int, error) {
	// allocate a JS Uint8Array for the chunk size you'll stream
	uint8Array := js.Global().Get("Uint8Array").New(len(chunkData))
	// copy bytes from Go memory to JS memory
	js.CopyBytesToJS(uint8Array, chunkData)
	// enqueue the chunk into the JS stream
	w.controller.Call("enqueue", uint8Array)
	return len(chunkData), nil
}

func (w *jsStreamWriter) Close() {
	w.controller.Call("close")
}

func StreamCorpusExportJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		var streamController js.Value

		// create the javascript object that the client js can stream the data from
		bridge := js.Global().Get("Object").New()
		bridge.Set("start", js.FuncOf(func(this js.Value, args []js.Value) any {
			streamController = args[0]
			writer := &jsStreamWriter{controller: streamController}

			// write data to the stream
			go func() {
				defer writer.Close()
				// call zip export
				err := mwfs.ZipFS(writer)
				if err != nil {
					streamController.Call("error", err.Error())
					return
				}
			}()

			return nil
		}))

		return js.Global().Get("ReadableStream").New(bridge)
	})
}

func main() {
	c := make(chan struct{})

	// add mime extentions that may not exist by default
	mime.AddExtensionType(".mht", "multipart/related")
	mime.AddExtensionType(".mhtml", "multipart/related")

	// all the stuff you wanna call from js
	js.Global().Set("goIngestFile", IngestFileJS(&FileSystem))
	js.Global().Set("goGetFileContent", GetFileContentJS(&FileSystem))
	js.Global().Set("goListCorpus", ListCorpusJS(&FileSystem))
	js.Global().Set("goKillCorpus", KillCorpusJS(&FileSystem))
	js.Global().Set("goGetMhtAsHtml", Mht2HtmlJS(&FileSystem))
	js.Global().Set("goSearch", SearchJS())
	js.Global().Set("goSaveMeta", SaveMetadataJS(&FileSystem, &InvertedIndex))
	js.Global().Set("goGetCorpusZipStream", StreamCorpusExportJS(&FileSystem))
	// initialize the filesystem
	FileSystem.Init()

	// initialize the inverted index (the js should immediately load it)
	InvertedIndex = impl.NewBm25()
	invIndxData, err := FileSystem.ReadIndexData()
	if err != nil {
		log.Fatal(err)
	}
	if err := InvertedIndex.LoadFromJsonData([]byte(invIndxData)); err != nil {
		log.Fatal(err)
	}

	// grab the map
	FileId2Title, err = FileSystem.LoadId2Title()
	if err != nil {
		log.Fatal(err)
	}

	<-c
}
