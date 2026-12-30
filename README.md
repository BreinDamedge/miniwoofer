# miniwoofer
Search engine with an identity crisis.
miniwoofer is an on device search engine for local archived static web pages.

# Building The Project
Build scripts are included in the repo. Make sure you have golang installed and you should be off to the races.

# Offline Availability
When miniwoofer is installed as a PWA through chrome it becomes accessible offline because it caches all the resources to your device. If YOU (DEVS) add files to the project, be sure to update the service worker (pwaInstallServiceWorker.js) with the new file names so that they are installed and cached properly.
