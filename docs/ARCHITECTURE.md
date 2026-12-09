# High Level Architecture:
SQLite database baybeeeee.
data that needs storing in sqlite:
each document has:
- title
- id
- keywords
- content
- tags (optional)

inverted index:
this is handled currently by the bm25 data structure

# Project File Structure
```
.metadata/
cmd/
corpus/
docs/
impl/
config.toml
queries.toml
```

### .metadata/
.metadata is to contain the serialized index files, and sqlite data. (so far `bm25.json` & `database.db`)

#### Index
Document Id: suffix of filepath starting after `config.CorpusPath`
#### MetaDB
Document Id: match Index

### corpus/
All indexed documents go here.

### cmd/
this folder contains the .go files which are expected to be run when using this software.

# Optimizers
not yet...

# Indexing Files
On ingestion, all files need to be renamed to a UUID. Given the golang stdlib seems to have just v4 and v7 implemented, I choose v7 as it gives convenient timestamps for ingestion which may be useful for versioning multiple copies of the same archived url.
    > Upon further reflection, the mthml documents contain a time stamp of their own so those values will be preferable for that kind of version control since that time marks when the data was collected from the internet, instead of marking the time that miniwoofer has ingested it. For ongoing use, those values will probably be similar, or at least correlated, but in the case of ingesting a large corpus of documents at once, renaming and timestamping the files will not provide much utility for that sort of thing. In this case, either UUID scheme is fine. Alternatively, you could use a UUID4, with the "Date" field of the document if it is provided.

The `Date:` header (defined [here](https://www.rfc-editor.org/rfc/rfc5322.html)) may be useful to place in the title of an archived page on it's host filesystem. that way the timestamp of the snapshot can be used when needed (for example, choosing content to serve when there are two different page archives with the same URL).
