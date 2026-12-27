# DramaDesk · Windows x64
Extract the entire ZIP to a writable folder. Keep all three executables together. Launch DramaDesk.exe with Microsoft Edge installed. It opens Edge in app mode using an ephemeral loopback-only Go process. Use Pause or Cancel before closing the window if you want to stop work. Queued exports continue while the background process runs. After 90 seconds without activity the idle process exits. Reopen the EXE if a suspended window loses its session. Executables are not signed by this project.

Browse the combined Hongguo collections or enter a film title and episode count manually. Search and genre filtering apply to loaded titles only. Choosing a poster opens details and links to the public player. Use for export fills the title and count. It does not supply media. Catalogue and artwork require network access and may be restricted by region. No Android login, offline cache extraction, playback decryption, automatic Hongguo full-series retrieval, thumbnail generation or upload.

Use either a dedicated folder containing 001.mp4 through N.mp4 (the last number before the extension is used) or one direct HTTPS MP4 link per line in playback order. Use trusted files and URLs only. Every episode needs video and audio. Links are processed in order and the episode identity cannot be inferred from their content. The program doesn't detect different URLs containing identical footage. Completed source downloads stay in the queue cache until success or cancellation. Keep space for all downloaded inputs in your Windows profile and twice the output size in your chosen export folder.

Original mode (default) copies matching H.264 and AAC streams without re-encoding. For incompatible sources choose portrait or landscape. Both re-encode to 30 fps H.264 with black padding and stereo AAC. Optional SRT must be a single UTF-8 timeline covering the film. It becomes a selectable subtitle track. AMD AMF requires compatible drivers and FFmpeg support. On AMD encoder failure the full job restarts on CPU and reuses completed downloads. Default CPU encoding can take considerable time. Test a short export first. Keep your originals.

## Build and provenance
Original Go source and embedded HTML in source/. Go 1.24.4, standard library only. Linux tests require FFmpeg and ffprobe on PATH. Run go test -v. Build from source/ in Windows PowerShell with
    go build -trimpath -ldflags="-s -w -H windowsgui" -o ../DramaDesk.exe .
Public catalogue from https://hongguoduanju.com/ via embedded metadata. No third-party downloader source included.
FFmpeg and ffprobe from Gyan 9.1 essentials https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip
Original archive SHA256 b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd verified against publisher. See LICENSE for bundled FFmpeg GPL. Upstream sources https://ffmpeg.org/releases/ and build information https://www.gyan.dev/ffmpeg/builds/ . Do not redistribute without satisfying applicable source obligations.

## Phase 2B discovery
The homepage, three Hongguo category pages (real-drama, ai-drama, comic-drama) and rank/hot-drama supply a changing selection. Rank numbers apply only to matching titles. The feed indicator shows partial availability. Filters search loaded titles, metadata, actors, roles and series IDs. Separate terms with spaces. Search is limited to the current catalogue. Open a poster for details. A missing synopsis can trigger a public detail request. The site-reported accessible count refers to the public page and does not guarantee playback or file availability for any account or location. Use for export copies metadata only. Check that the source folder or links correspond to the chosen drama.

## Phase 2C · queue and library
Use Load page to append the next Hongguo category results. The observed three category feeds each reported 34 pages. Page 1 also includes featured and ranking feeds. Refresh resets browsing to page 1. Search applies to loaded results. A partial response offers a retry. Save a drama from its detail dialog. The Favourites button shows saved metadata even when a title leaves the current selection. Art may expire or require internet access.

Jobs run one at a time. Pause interrupts the current operation. Resume checks completed source clips, downloads any unfinished episode from the start and rebuilds the film. Encoding progress is not checkpointed. The other queued jobs continue. If the process exits, unfinished jobs return paused. Retry uses the same inputs. For expired URLs or changed settings cancel the job and enqueue a new one. Avoid changing source files mid-job. Cancel deletes that job's download cache. Removing a history record leaves the exported MP4 intact.

On Windows the queue and favourites are under %APPDATA%\DramaDesk. The state file and window token use Windows DPAPI for the current account. Pending direct links are stored in state until cancellation or success. Cached videos themselves are ordinary media files. Abrupt process termination can leave temporary .drama-* folders in the output directory. Linux is a test build with an isolated profile and plain user-only state. Windows launch, DPAPI, re-opening a running instance and physical GPU acceleration require Windows verification.

Regression checks on Linux use go test -race ./... and go vet ./... . For live checks install Python Playwright, point CHROMIUM at a compatible Chromium executable, build with go build -o /tmp/desk . and run python live_check.py /tmp/desk. The test expects live pages 1 and 2 and creates short input clips locally.

## Phase 2D • Watch and export
The feature panel follows the first matching show. Sort by rating, length or title. Preview streams the public video identified by the Hongguo player's video element through the local session. No preview file is added to the export queue. Use Official player if playback is unavailable. Under Export history, Play opens an existing saved MP4 with seek support. Keep files in their original output location.

For a full film, open Import complete series. Paste the HTTPS address of a trusted distributor's JSON list or the JSON text itself. An ordinary drama page URL will not work. The following is a format illustration only. Replace the example URLs with direct MP4 links.

```json
{"title":"Film","count":2,"episodes":[
  {"number":1,"url":"https://example.invalid/1.mp4"},
  {"number":2,"url":"https://example.invalid/2.mp4"}
]}
```

Check & load episodes validates numbering and URL structure. Review the title, list and output path before choosing Queue download & merge. Media compatibility is checked during download. Lists are limited to 3 MiB and 2,000 sequential numbers starting at 1. Repeated URLs and duplicate or missing numbers are rejected. The app cannot verify the declared count against a publisher's complete inventory.

By default all episodes are included. Expand the episode count and click numbers to exclude or restore episodes. Provide the full URL list even for a selection. Partial films use a filename suffix and require removing full-film subtitles. For a partial local export, only selected files are required. Completed downloads are cached per job. Changing the selection requires a new job.

Additional browser check on Linux: set DESK_BINARY to the compiled Linux test binary and CHROMIUM to a Chromium executable, then run python import_check.py.

## Phase 2E · Browse by genre and play a series

1. Select Discover or one of the six genre tabs. Each genre loads Hongguo's own live-action category page. Load additional pages in that collection. Search applies to the titles and metadata loaded so far.
2. Preview opens the title's single public preview. Use the official player link for other viewing options. A preview does not provide a series file list.
3. For your own series, choose a numbered local folder or expand Import complete series. Paste an HTTPS list address or list text, or choose a JSON, M3U or RSS file. Review the loaded episode total and order. Lists replace the current title and links.
4. Expand the episode count to choose a subset. Play selected episodes opens the list in order without first creating a combined film. The active source list is in memory and is replaced by the next playlist. Previous, Next, episode jump, playback rate and automatic advance work with playable MP4s. Web playback needs the source to serve video/mp4 and browser-compatible codecs. Seeking needs HTTP range support.
5. Queue the export. New merged MP4s contain episode chapters preserving original episode numbers even for subsets. Open Export history → Play for chapter navigation. Older exports without chapters play normally. Chapter boundaries use each processed clip's duration. Small differences in frame timing are possible.

### Supported full-series inputs

The JSON format above validates an explicit declared total. Ordered extended M3U uses one direct HTTPS MP4 link per line. The first line must be #EXTM3U. An optional #PLAYLIST: title names the film. HLS streams, media segments, embedded credentials and DRM are not supported. An illustrative list is below.

```text
#EXTM3U
#PLAYLIST:My series
https://example.invalid/episode1.mp4
https://example.invalid/episode2.mp4
```

Single-season RSS 2.0 needs a channel title and one video/mp4 enclosure per item. Episode numbers must be unique and consecutive from 1, using episode or itunes:episode. Item order is corrected. Only entries actually supplied are included. M3U and RSS cannot establish whether a publisher omitted later episodes. Confirm the total independently before queuing. These examples describe required fields and do not point to downloadable media.

```xml
<rss version="2.0"><channel><title>My series</title>
<item><episode>1</episode><enclosure type="video/mp4" url="https://example.invalid/episode1.mp4"/></item>
<item><episode>2</episode><enclosure type="video/mp4" url="https://example.invalid/episode2.mp4"/></item>
</channel></rss>
```

Regression check for genre browsing, numbered local episode playback, auto-next, speed and chapter navigation on Linux with Playwright and FFmpeg installed: set CHROMIUM to your browser executable and run python navigation_check.py /tmp/desk.
