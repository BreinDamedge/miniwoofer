# miniwoofer
Search engine with an identity crisis.
miniwoofer is an on device search engine for local archived static web pages.


# Search Configuration
...

# Building The Project:
1. ensure golang is installed
1. from the root directory of the project running `go run ./cmd/miniwoofer` will compile and start the project (replace `run` with `build` to compile to an executable instead)

# Test Corpus
Test corpus has been thrown together. Any files needed for parsing tests should be added to this.  
You can find it [here](https://drive.google.com/file/d/15CUxD-218IN0oBTnLGVwxu5gsAacGfqU/view?usp=sharing)  


# Attribution
Gotta attribute to w3schools if we use [this](https://www.w3schools.com/css/tryit.asp?filename=trycss_template3) CSS template for markdown document rendering. I assume we'll make our own but I'm not feeling artistic atm so template for testing.


# Offline Availability
When miniwoofer is installed as a PWA through chrome it becomes accessible offline because it caches all the resources to your device. If YOU (DEVS) add files to the project, be sure to update the service worker (pwaInstallServiceWorker.js) with the new file names so that they are installed and cached properly.
