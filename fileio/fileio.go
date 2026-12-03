//go:build js && wasm

package fileio

import (
	"context" // what is this? https://pkg.go.dev/context it creates the Context type (so informative) but it's used for IPC it looks like.
	"fmt"
	"io"
	"log"
	"uuid" // for file name generation

	"syscall/js"

	"github.com/hack-pad/hackpadfs"           // https://pkg.go.dev/github.com/hack-pad/hackpadfs
	"github.com/hack-pad/hackpadfs/indexeddb" // https://pkg.go.dev/github.com/hack-pad/hackpadfs/indexeddb
)

const FS_NAME = "miniwoofer-fs"
const CORPUS_PATH = "corpus"

// 0755
const CORPUS_PERMS = 0644

type MWFS struct {
	fs *indexeddb.FS
}

func (mwfs *MWFS) Init() error {
	ctx := context.Background()

	// Initialize it if it doesn't exist and load it if it already does.
	fs, err := indexeddb.NewFS(ctx, FS_NAME, indexeddb.Options{}) // what are the options?
	if err != nil {
		log.Fatal("failed to init indexeddb fs:", err)
	}

	// if directory structure does not exist create it
	fs.Mkdir(CORPUS_PATH, CORPUS_PERMS)

	mwfs.fs = fs
	return err
}

// returns a UUID4
func (mwfs *MWFS) NewName() string {
	return uuid.NewV4().String()
}

func (mwfs *MWFS) KILL_THE_WHOLE_FILESYSTEM_BE_REALLY_SURE_IF_YOU_CALL_THIS() error {
	ctx := context.Background()
	return mwfs.fs.Clear(ctx)
}

// Exists() function for document ids
func (mwfs *MWFS) InCorpus(filename string) bool {
	filePath := CORPUS_PATH + "/" + filename
	_, err := mwfs.fs.Stat(filePath)
	if err != nil {
		return false
	}
	return true
}

func ImportFileFromJS(this js.Value, args []js.Value) (string, string, error) {
	if len(args) < 2 {
		return "", "", fmt.Errorf("Not enough args in call to ImportFileFromJS: expected 2, got %d\n", len(args))
	}
	name := args[0].String()
	content := args[1].String()
	return name, content, nil // this is name from disk. might remap that to new uuid in future or that can be handled by something else
}

func (mwfs *MWFS) WriteFile(filename string, data string) error { // ONLY WRITES TO CORPUS DIR RN
	// wrapper around write file
	// filename needs to be only the endmost section of the filepath (so like the name)
	// and then the path is generated from that.
	filePath := CORPUS_PATH + "/" + filename
	file, err := hackpadfs.Create(mwfs.fs, filePath)
	if err != nil {
		log.Fatal("failed to create file:", err)
		return err
	}
	if _, err := hackpadfs.WriteFile(file, []byte(data)); err != nil {
		log.Fatal("failed to write file:", err)
		return err
	}
	file.Close()
	return nil
}

func (mwfs *MWFS) ReadFile(filepath string) ([]byte, error) {
	readFile, err := mwfs.fs.Open(filepath)
	if err != nil {
		return []byte{}, err
	}
	defer readFile.Close()

	data, err := io.ReadAll(readFile)
	if err != nil {
		return []byte{}, err
	}

	return data, nil
}

func (mwfs *MWFS) ReadDocument(filename string) ([]byte, error) {
	filePath := CORPUS_PATH + "/" + filename
	return mwfs.ReadFile(filePath)
}

func (mwfs *MWFS) PrintCorpus() {
	// for f in filesystem print the path
	var walkFn hackpadfs.WalkDirFunc = func(path string, d hackpadfs.DirEntry, err error) error {
		fmt.Println(path)
		return err
	}
	hackpadfs.WalkDir(mwfs.fs, CORPUS_PATH, walkFn)
}

func (mwfs *MWFS) ListCorpus() ([]string, error) {
	// returns a list of filepaths in the corpus path
	var files []string
	err := hackpadfs.WalkDir(mwfs.fs, CORPUS_PATH, func(path string, d hackpadfs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		log.Fatal("Corpus Listing Failed:", err)
	}
	return files, err
}
