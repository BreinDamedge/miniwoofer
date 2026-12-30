//go:build js && wasm

package fileio

import (
	"bytes"
	"context" // what is this? https://pkg.go.dev/context it creates the Context type (so informative) but it's used for IPC it looks like.
	"encoding/json"
	"fmt"
	"io"
	"log"
	"uuid" // for file name generation

	"syscall/js"

	"github.com/hack-pad/hackpadfs"           // https://pkg.go.dev/github.com/hack-pad/hackpadfs
	"github.com/hack-pad/hackpadfs/indexeddb" // https://pkg.go.dev/github.com/hack-pad/hackpadfs/indexeddb

	"miniwoofer/impl"

	"archive/zip"
)

const FS_NAME = "miniwoofer-fs"
const CORPUS_PATH = "corpus"

// or 0755
const CORPUS_PERMS = 0644

const METADATA_PATH = ".metadata"
const METADATA_PERMS = 0644
const INDEX_FILENAME = "bm25.json"
const ID2TITLE_FILENAME = "id2title.json"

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

	mwfs.fs = fs
	// mwfs.KILL_THE_WHOLE_FILESYSTEM_BE_REALLY_SURE_IF_YOU_CALL_THIS() // use for initial startup testing

	// if directory structure does not exist create it
	mwfs.fs.Mkdir(CORPUS_PATH, CORPUS_PERMS)
	mwfs.fs.Mkdir(METADATA_PATH, METADATA_PERMS)

	// if metadata doesn't exist create dummies
	if !mwfs.Exists(METADATA_PATH + "/" + INDEX_FILENAME) {
		dummy := impl.NewBm25()
		data, err := dummy.DumpJsonData()
		if err != nil {
			log.Fatal("failed to dump dummy bm25 invIndex:", err)
		}
		mwfs.WriteIndexData(string(data)) // empty json
	}
	if !mwfs.Exists(METADATA_PATH + "/" + ID2TITLE_FILENAME) {
		dummy := map[string]string{}
		if err := mwfs.SaveId2Title(dummy); err != nil {
			log.Fatal("failed to dump dummy map:", err)
		}
	}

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

func (mwfs *MWFS) Exists(filepath string) bool {
	_, err := mwfs.fs.Stat(filepath)
	if err != nil {
		return false
	}
	return true
}

// Exists() function for document ids
func (mwfs *MWFS) InCorpus(filename string) bool {
	filepath := CORPUS_PATH + "/" + filename
	return mwfs.Exists(filepath)
}

func ImportFileFromJS(this js.Value, args []js.Value) (string, string, error) {
	if len(args) < 2 {
		return "", "", fmt.Errorf("Not enough args in call to ImportFileFromJS: expected 2, got %d\n", len(args))
	}
	name := args[0].String()
	content := args[1].String()
	return name, content, nil // this is name from disk. might remap that to new uuid in future or that can be handled by something else
}

func (mwfs *MWFS) WriteFile(filepath string, data string) error { // ONLY WRITES TO CORPUS DIR RN
	file, err := hackpadfs.Create(mwfs.fs, filepath)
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

func (mwfs *MWFS) WriteDocument(filename string, data string) error { // ONLY WRITES TO CORPUS DIR RN
	filepath := CORPUS_PATH + "/" + filename
	mwfs.WriteFile(filepath, data)
	return nil
}

func (mwfs *MWFS) WriteIndexData(data string) error { // ONLY WRITES TO CORPUS DIR RN
	filepath := METADATA_PATH + "/" + "bm25.json"
	mwfs.WriteFile(filepath, data)
	return nil
}

func (mwfs *MWFS) ReadIndexData() ([]byte, error) { // ONLY WRITES TO CORPUS DIR RN
	filepath := METADATA_PATH + "/" + INDEX_FILENAME
	data, err := mwfs.ReadFile(filepath)
	if err != nil {
		return []byte{}, err
	}
	return data, nil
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
			files = append(files, path[len(CORPUS_PATH)+1:]) // plus one for path separator
		}
		return nil
	})
	if err != nil {
		log.Fatal("Corpus Listing Failed:", err)
	}
	return files, err
}

func (mwfs *MWFS) SaveMapJson(stringMap map[string]string, filepath string) error {
	b, err := json.Marshal(stringMap)
	if err != nil {
		return err
	}
	return mwfs.WriteFile(filepath, string(b))
}

func (mwfs *MWFS) LoadMapJson(filepath string) (map[string]string, error) {
	b, err := mwfs.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	stringMap := make(map[string]string)
	err = json.Unmarshal(b, &stringMap)
	if err != nil {
		return nil, err
	}
	return stringMap, nil
}

func (mwfs *MWFS) SaveId2Title(id2titleMap map[string]string) error {
	return mwfs.SaveMapJson(id2titleMap, METADATA_PATH+"/"+ID2TITLE_FILENAME)
}

func (mwfs *MWFS) LoadId2Title() (map[string]string, error) {
	id2Title, err := mwfs.LoadMapJson(METADATA_PATH + "/" + ID2TITLE_FILENAME)
	if err != nil {
		return nil, err
	}
	return id2Title, nil
}

func (mwfs *MWFS) ZipFS() ([]byte, error) {
	// make a buffer to write the zip to
	buff := new(bytes.Buffer)

	// make a zip writer so you can use AddFS
	zipWriter := zip.NewWriter(buff)

	// use AddFS (if you can. with the root directory being the corpus dir)
	if err := zipWriter.AddFS(mwfs.fs); err != nil {
		return []byte{}, err
	}

	if err := zipWriter.Close(); err != nil {
		return []byte{}, err
	}

	// dump the writer (or whatever's been written to), along with a nil error
	return buff.Bytes(), nil
}
