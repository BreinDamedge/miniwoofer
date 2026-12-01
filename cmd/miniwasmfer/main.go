//go:build js && wasm

package main

import (
	"fmt"
	"log"
	"strings"
	"syscall/js"

	"github.com/breindamedge/minimhtml"

	"miniwoofer/fileio"
)

var FileSystem = fileio.MWFS{}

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
				labelParts := strings.Split(args[0].String(), ".")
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
						ext = "txt"
					}
				}
				name := FileSystem.NewName() + "." + ext
				content := args[1].String()
				err := FileSystem.WriteFile(name, content)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				resolve.Invoke()
			}()

			return nil
		})

		// since the js.Funcof is an async function we need to return a promise (which i guess is
		// a js.Func type still)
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
			// reject := pArgs[1] // do i need this reject when the other function doesn't have an error path?

			go func() { //returns a string
				filename := args[0].String()
				content := string(FileSystem.ReadFile(filename))
				// return js.ValueOf(content)

				resolve.Invoke(js.ValueOf(content))
			}()

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})
}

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

func Mht2HtmlJS(mwfs *fileio.MWFS) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		handler := js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			resolve := pArgs[0]

			go func() { //returns a string
				filename := args[0].String()
				content, err := minimhtml.BuffMht2Html(FileSystem.ReadFile(filename))
				if err != nil {
					log.Fatal(err)
				}
				resolve.Invoke(js.ValueOf(content))
			}()

			return nil
		})

		// now return the function that returns the promise
		return js.Global().Get("Promise").New(handler)
	})
}

func Hello(this js.Value, args []js.Value) any {
	fmt.Println("hello world!")
	return "hello"
}

func main() {
	c := make(chan struct{})

	// so goRegisterFile is now registered on the window object in js.
	// js.Global().Set("goIngestFile", js.FuncOf(IngestFile))
	js.Global().Set("goIngestFile", IngestFileJS(&FileSystem))
	js.Global().Set("goGetFileContent", GetFileContentJS(&FileSystem))
	js.Global().Set("goPrint", js.FuncOf(Hello))
	js.Global().Set("goListCorpus", ListCorpusJS(&FileSystem))
	js.Global().Set("goKillCorpus", KillCorpusJS(&FileSystem))
	js.Global().Set("goGetMhtAsHtml", Mht2HtmlJS(&FileSystem))

	// initialize the filesystem
	FileSystem.Init()

	<-c // return from the channel I think
}
