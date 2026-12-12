While working on minimhtml I figured that I should take a moment to think about what capabilities the mhtml parser will actually need to be usful, so I took a moment to think about what I'd like miniwoofer to be able to do and how the parser can support that. The thing that came to mind most quickly, was rewriting links to external documents (internet facing urls) to point to local copies of those documents/resources when they are present on the miniwoofer server. In order to do that there are several maps of url <-> resource (file on disk) that now need to be maintained. I thought about saving all the resources into seperate files (images, html, css) in a folder structure related to their urls, but I decided not to do that for two reasons:
1. this would make a second copy of every resource in each mhtml file
    > there might actually be some cases where you could save space, like if for instance two wiki pages link to the same image, you could delete the copies, but if you do that you'd also have to delete the original mhtml document that you pulled the images from and then if your indexese are ever destroyed or corrupted you're in a whole world of hurt, and you've lost the convenience of storing everything in mhtml from the first place.
2. If you chose to overwrite links in the saved html bodies, you'd need to keep an index of all the original outlinks they had anyway so that if you ever add or delete a document you can update the modified links
    > this is to say if you are modifying the links and caching the results of that modification, you need to maintain those modifications and potentially revert or further modify them as your corpus changes over time. because of that, it would be simpler to keep the links in their original format and overwrite them every time. It will result in duplication of work, but for the time being that is okay with me.

here are some notes I took while trying to figure out the data format I'd need:
START:
k so let's real quick take a moment and brainstorm links and all that for miniwoofer documents because we need to figure out what we need to extract from the documents.

I should keep an index with document ids (uuids) and pair them with their resources

something like:
```json
"UUID12345.mht" : {
  "Location" : "https://yuppers.that/is/a-website.html",
  "Resources" : ["https://this.is/also/a-website.png", ...],
  "Outlinks" : ["www.outlink.gov", ...]
}
```

thoughts? well, that'd sorta work, but now it'd be nice to know what resources the outlinks map to. so if there's a way to include that it'd be good. outlinks is really more of a member of html resources. you could store them in the resources thing
```json
"UUID12345.mht" : {
  "Location" : "https://yuppers.that/is/a-website.html",
  "Resources" : [{"type" : "image/png", "Location" : "https://this.is/also/a-website/but/it/is-an-image.png"},
               {"type" : "text/html", "Location" : "https://this.is/also/a-website.html", "Outlinks" : [...]},
              ]
}
```

the only problem there becomes indexing alllll of this now. Ig you could leave that to sqlite then. actually start using it lol. It's either that or you start making some crazy datastructures that are constant time lookups in both directions. graph type beat.

mmmm sqlite doesn't index on anything other than keys hrm. might need to make a bunch of indexes then.

okay, if I keep a map that maps UUID <-> URL, then I can check for both existence of both. So UUID should map to it's root location (like the multipart/related url) and then urls should map to the UUID (mht) document in which they exist. that way it works for images and stuff.

so you have:
UUID -> baseURL
URL(any) -> UUID (document that contains that data. may be segment, may be full doc)
UUID -> Resources (Resources contain their location & their type. if you need the content, you parse it from an mhtml document)
additionally, `Resources` have an `Outlinks` field which is a list of all the outlinks they contain.

things to consider:
- [ ] how will you handle resources that have the same url (duplicates)

What functions do I need to make these maps?
- [ ] extract outlinks
- [ ] extract resources (Get locations kinda does this already)
- [ ] Rename files with uuids (to be implemented in miniwoofer, not minimhtml)
END-OF-NOTES

so now to implement all this. I should make a todo list and think a bit more before I start.



waaaait guys. I got another idea (I'm full of ideas, real ideas guy here) so, if the only reason that we're re-linking content is to map to pages that we already have, then can we map them to other files we have on disk?
okay, 2 questions to anwer:
- [ ] can a link link to a file on disk?
- [ ] can you "open a file from disk" when it's not really on disk and it's actually just a buffer in memory (yes in linux obviously but how in general)?
  * this would be so that we can open the mhtml file that's had it's html outlinks replaced with our local copies

and if all this is possible, now we're back to our miniwoofer running in a wasm app possibility again.

okay so we're getting a lot of trouble from using mhtml documents (I kind of dig them tho at this point and want to keep supporting them) but all this can be avoided by simply using a different extention like the singlefile extention that just grabs thhe page as html. That at least gets rid of all the serving troubles.

Now I'm thinking about a wasm app again and I'd like to write down why I think it would be a neat implementation:
1. so first of all it'd be cool to learn and I've been very inspired by codetto but beyond that,
1. The user experience would be so much better to just visit a webpage and click the install button and have it just work
  * you need to research and learn what will happen if you clear your chrome cache. This needs to be implemented in a way such that it does not delete your corpus.
1. no configuring nginx, no webserver, nothin' it's just a local app

So yeah mostly it'd be the incredible ease of use and install that would be the benefit.

I've taken some design notes in my notebook and now I'm going to try and make a little proof of concept.

time to make export export a zip file.

just added the github cloudflare app to the repo to see if it fixes the automatic deployment issue (there is no automatic deployment)

making the links appear as the titles: Search will return a list of ids and their matching titles. on display in the ui there will be the links as usual but they'll contain the data of the file id and the title. the title will be displayed and the id stored inside it somehow.
since this is the current code:
```js
      for (const name of files) { // get a list of file names dynamically from the filesystem
        const li = document.createElement("li");
        const lab = document.createElement("label");
        lab.textContent = name;
        lab.classList.add("link-button")
        lab.addEventListener("click", () => openPage(name));
        li.appendChild(lab);
        resultsList.appendChild(li);
```

I'll change it by changing the text content to the title and the openPage call will still point to the file id.
So I just need to figure out how to make the search function return two lists or a list of tuples.

