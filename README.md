# DramaDesk · Windows x64
Extract the entire ZIP to a writable folder on your Windows PC. Double-click Install-DramaDesk.exe to create D:\AI\DramaDesk, verify the package, copy the complete build and launch it. If that directory exists, setup chooses a fresh D:\AI\DramaDesk-2K-N folder and leaves the original untouched. The verification manifest checks for damaged files, not publisher identity. Setup needs a writable D: drive. For portable use launch DramaDesk.exe directly beside ffmpeg.exe and ffprobe.exe. Microsoft Edge is required. It opens Edge in app mode using an ephemeral loopback-only Go process. Use Pause or Cancel before closing the window if you want to stop work. Queued exports continue while the background process runs. After 90 seconds without activity the idle process exits. Reopen the EXE if a suspended window loses its session. Executables are not signed by this project.

Browse the combined Hongguo collections or enter a film title and episode count manually. Search and genre filtering apply to loaded titles only. Choosing a poster opens details and links to the public player. Download series shows whether an authorized download source exists for that title before anything is queued. Use my own files fills the title and count for MP4s already on your PC. Catalogue and artwork require network access and may be restricted by region. No Android login, offline cache extraction, playback decryption, automatic Hongguo full-series retrieval, thumbnail generation or upload.

Use either a dedicated folder containing 001.mp4 through N.mp4 (the last number before the extension is used) or one direct HTTPS MP4 link per line in playback order. Use trusted files and URLs only. Every episode needs video and audio. Links are processed in order and the episode identity cannot be inferred from their content. New desktop exports reject byte-identical episodes, even at different URLs. Re-encoded duplicates and incorrectly labelled content still require review. Completed source downloads stay in the queue cache until success or cancellation. Keep space for all downloaded inputs in your Windows profile and twice the output size in your chosen export folder.

Original mode (default) copies matching H.264 and AAC streams without re-encoding. For incompatible sources choose portrait or landscape. Both re-encode to 30 fps H.264 with black padding and stereo AAC. Optional SRT must be a single UTF-8 timeline covering the film. It becomes a selectable subtitle track. AMD AMF requires compatible drivers and FFmpeg support. On AMD encoder failure the full job restarts on CPU and reuses completed downloads. Default CPU encoding can take considerable time. Test a short export first. Keep your originals.

## Build and provenance
Original Go source and embedded HTML in source/. Go 1.24.4 with the included go-qrcode dependency and license under source/vendor. Linux tests require FFmpeg and ffprobe on PATH. Run go test -v. Build from source/ in Windows PowerShell with
    go build -trimpath -ldflags="-s -w -H windowsgui" -o ../DramaDesk.exe .
    go build -trimpath -ldflags="-s -w" -o ../Install-DramaDesk.exe ./cmd/setup
Public catalogue from https://hongguoduanju.com/ via embedded metadata. No third-party downloader source included.
FFmpeg and ffprobe from Gyan 9.1 essentials https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip
Original archive SHA256 b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd verified against publisher. See LICENSE for bundled FFmpeg GPL. Upstream sources https://ffmpeg.org/releases/ and build information https://www.gyan.dev/ffmpeg/builds/ . Do not redistribute without satisfying applicable source obligations.

## Phase 2B discovery
The homepage, three Hongguo category pages (real-drama, ai-drama, comic-drama) and rank/hot-drama supply a changing selection. Rank numbers apply only to matching titles. The feed indicator shows partial availability. Filters search loaded titles, metadata, actors, roles and series IDs. Separate terms with spaces. Search is limited to the current catalogue. Open a poster for details. A missing synopsis can trigger a public detail request. The site-reported accessible count refers to the public page and does not guarantee playback or file availability for any account or location. Use my own files copies metadata only. Check that the source folder or links correspond to the chosen drama.

## Phase 2C · queue and library
Use Load page to append the next Hongguo category results. The observed three category feeds each reported 34 pages. Page 1 also includes featured and ranking feeds. Refresh resets browsing to page 1. Search applies to loaded results. A partial response offers a retry. Save a drama from its detail dialog. The Favourites button shows saved metadata even when a title leaves the current selection. Art may expire or require internet access.

Jobs run one at a time. Pause interrupts the current operation. Resume checks completed source clips, resumes an unfinished episode when the server validates the byte range or restarts it otherwise and rebuilds the film. Encoding progress is not checkpointed. The other queued jobs continue. If the process exits, unfinished jobs return paused. Retry uses the same inputs. For expired URLs or changed settings cancel the job and enqueue a new one. Avoid changing source files mid-job. Cancel deletes that job's download cache. Removing a history record leaves the exported MP4 intact.

On Windows the queue and favourites are under %APPDATA%\DramaDesk. The state file and window token use Windows DPAPI for the current account. Pending direct links are stored in state until cancellation or success. Cached videos themselves are ordinary media files. Abrupt process termination can leave temporary .drama-* folders in the output directory. Linux is a test build with an isolated profile and plain user-only state. See TESTS.txt for the Windows checks performed in Phase 2H.

Regression checks on Linux use go test -race ./... and go vet ./... . For live checks install Python Playwright, point CHROMIUM at a compatible Chromium executable, build with go build -o /tmp/desk .nd run python live_check.py /tmp/desk. The test expects live pages 1 and 2 and creates short input clips locally.

## Phase 2D • Watch and export
The feature panel follows the first matching show. Sort by rating, length or title. Preview streams the public video identified by the Hongguo player's video element through the local session. No preview file is added to the export queue. Use Official player if playback is unavailable. Under Export history, Play opens an existing saved MP4 with seek support. Keep files in their original output location.

For a full film, open Import complete series. Paste the HTTPS address of a trusted distributor's JSON list or the JSON text itself. An ordinary drama page URL will not work. The following is a format illustration only. Replace the example URLs with direct MP4 links.

```json
{"title":"Film","count":2,"episodes":[
  {"number":1,"url":"https://example.invalid/1.mp4"},
  {"number":2,"url":"https://example.invalid/2.mp4"}
]}
```

Check & load episodes validates numbering and URL structure. Review the title, list and output path before choosing Download & merge to one MP4. Media compatibility is checked during download. Lists are limited to 3 MiB and 2,000 sequential numbers starting at 1. Repeated URLs and duplicate or missing numbers are rejected. The app cannot verify the declared count against a publisher's complete inventory.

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

## Phase 2F · Discovery, sources and playback memory

**Hongguo.** Open a poster and choose Find episode pages. The app reads the public player for that series ID, checks reported access and looks for a preview and visible lock icons. This does not log into a phone account. Website indicators do not describe Android availability. The user reports all episodes playable inside the Android app. Controls on the first rendered tab are not proof of playable files or download permission. The Hongguo website link remains available. Public pages can change by date, network and region.

**Searching.** Choose a genre or More genres. Type a title, cast name, keyword or ID. Search 3 more pages appends up to three pages to the current collection and repeats the filter. A partial feed response stops expansion. This is not a global search across unseen pages.

**Independent series source.** Import complete series accepts https://archive.org/details/ITEM identifiers as well as the previous formats. The Undersea Kingdom shortcut reads https://archive.org/details/undersea-kingdom-1936 (Republic Pictures). It loads metadata only. Review numbers, select episodes and use Play selected episodes or Download & merge to one MP4. A source needs public MP4 filenames starting or ending with episode numbers 1 through N. Duplicate numbers and gaps are rejected. Unnumbered files are ignored, so confirm the final count and sequence. No Archive media is included. Check the item's distribution terms separately before republishing. For incompatible original streams, select portrait or landscape conversion.

**Resume.** The player remembers positions every five seconds, on pause and on close. Continue watching shows up to six recently watched saved films or previews. Start over resets the active title. Reopen the same ordered selection and source paths to resume a local or HTTPS playlist. Its bookmark uses a source fingerprint rather than a second saved list of links. Changed source URLs may create new bookmarks. Up to 120 positions are retained within the existing user profile. Ending a title clears its bookmark.

**Recovery.** Each transfer can make up to three attempts for interrupted bodies, transient connection errors, HTTP 408 and server errors. Compatible hosts supporting strong ETags and validated HTTP byte ranges can resume an unfinished episode. A changed resource or missing validator requires downloading that episode again. Cancelling clears the job cache. Retries cannot restore expired links.

**Direct title lookup.** Paste an ID such as 7722809479158320153 or https://hongguoduanju.com/player/7722809479158320153 into the search box. Press Enter or choose Open series. The Hongguo detail URL with series_id also works. This fetches public series metadata and opens the detail panel. Short tracking links and Android private app data are not imported.

## Reproducing the Phase 2F checks
From source/ on Linux run go test -race ./... and go build -o /tmp/desk . With Python Playwright installed and CHROMIUM set to a compatible browser, run python discovery_check.py /tmp/desk and python navigation_check.py /tmp/desk. Live availability, episode counts and ranking order can change. python archive_check.py /tmp/desk requests 1 KiB byte ranges and checks MP4 signatures for a 12-part archive item. It does not download the complete item.

## Phase 2G · Guest viewing and watch history

There is no sign-in step. Choose a poster, then Find episode pages. DramaDesk displays episode URLs explicitly published in the website's TVSeason metadata for this series. Episode links open Hongguo in a browser. Phone QR encodes that same public URL locally. It does not include the desktop session key, cookies, account information or local paths. No QR is needed to play a preview or use the export queue.

The web page count can be smaller than the episode count shown on your Android phone. A page listing does not guarantee playback, export permission or a downloadable file. Only the public preview plays directly from the web inside DramaDesk. For a complete export choose numbered local MP4s or import an authorised series list. After a successful export, expand Export history and choose Chapters TXT to save timestamp lines from the final file. The text retains original episode numbers for partial selections.

Watch history keeps the latest state of up to 250 titles in the local profile, including finished videos. Continue watching remains a separate list of unfinished playback positions. Removing a watch record also removes its resume position. Clear history asks for confirmation and leaves files, exports and favourites intact. For a playlist, reopen the same ordered inputs to resume. Watching a page outside DramaDesk is not tracked.

Build dependencies include github.com/skip2/go-qrcode at da1b6568686e. See source/vendor/github.com/skip2/go-qrcode/LICENSE. For the guest QR browser test, install zxing-cpp and Pillow in addition to Playwright, specify CHROMIUM and run python guest_check.py /tmp/desk with a Linux test build. The test decodes the on-screen QR independently.

## Phase 2H · Windows and series verification

Close the previous DramaDesk window and let its idle server exit before switching builds. If the previous instance is still active, launching another copy opens that existing instance. The installer never replaces an existing folder. The Windows account retains its queue and watch history.

Use Find episode pages to compare published guest pages with the catalogue total. Only the public preview is streamed in the app. The 2H review found no supported complete Hongguo download feed. An official player page, QR or catalogue ID does not authorize or supply an export.

For an authorized series, expand Import complete series. The Undersea Kingdom shortcut reads live Internet Archive metadata. Confirm the displayed total against the source. Review the links and selection before queuing. Original mode remuxes video on a common 90 kHz clock and writes millisecond chapters. New UI exports check for byte-identical inputs with SHA-256. Archive checksums use published SHA-1 values for integrity where available, associated by exact URL. Edits to the list can change coverage and order. These checks cannot prove the narrative identity of mislabeled or re-encoded footage. Older queued jobs retain their original input settings. All exports now check chapter count, labels, order and timing before saving.

To independently compare an Original export with retained originals, run Python 3.11 or later with the inputs in exact episode order.

    python source/verify_original.py --ffmpeg ./ffmpeg.exe Film.mp4 001.mp4 002.mp4

This compares H.264 Annex B and AAC payloads separately. It does not compare timestamps, titles, subtitles or encoded conversions. See TESTS.txt for real Windows evidence and the existing automated regression suite. For native Go tests compile with go test -c -o <package-folder>/DramaDeskTests.exe . and run the test EXE from the repository root with both media tools beside the test EXE. Run go test ./cmd/setup separately.

## Phase 2I · Match a licensed series

Choose a catalogue title and select **Match licensed list**. In the import panel, select an authorized JSON file or enter its HTTPS address. The app requires the same SeriesID and Count as the selected catalogue entry. **Remove match** returns to standalone import. **Use my own files** starts the numbered folder workflow. Matching metadata cannot establish licensing, ownership or episode availability on Hongguo. The website remains a guest discovery and preview source.

For a working public example open **Import complete series** and select the Undersea Kingdom button with 12 checked sources. This loads the bundled source/undersea.json. Review the source license, expand the ordered episode list, choose a destination and queue the download. The older Internet Archive shortcut still refreshes live metadata. The bundled list uses an archive mirror and a fixed snapshot of the original files. If a mirror changes, refresh from a trusted source. Never replace a digest merely to make a failed check pass.

For the stricter JSON format, include Title, Count, SeriesID, LicenseURL and Episodes. Each episode needs Number, EpisodeID, URL and SHA256. Use a stable public ID, an HTTPS license reference, unique IDs, complete numbering from 1 through Count, direct HTTPS MP4 links and unique 64-digit hexadecimal SHA-256 values. Keep credentials out of IDs. Obtain digests independently from a trusted distributor. The app checks the reference format and file integrity. It cannot authenticate the issuer or evaluate the license. Only use sources you have permission to download and combine. Plain lists without identity fields continue to work with their earlier, weaker checks.

The app orders the list, locks its count and links, and fetches up to four episodes concurrently. It rechecks cached bytes against the expected digest before compilation. A checksum mismatch fails the job and discards the mismatched cached file. Retry reuses the other verified files. For a changed list, cancel the old job and import the new one. For a subset, the episode numbers and hashes refer to the original list. Streaming playback does not hash the complete file.

After saving, expand **Export history** and select **Episode receipt**. The JSON contains the series ID, declared total and selected source numbers, IDs and hashes. It omits direct links and license URLs. The hashes describe input files, not the resulting MP4. Deleting the export record removes its stored receipt. Original mode copies compatible streams. In portrait or landscape mode the queue shows the encoder, episode number and current percentage. CPU fallback remains enabled.

## Phase 2J · Choose where the episodes come from

**Make one film** starts with one question: where do the episodes come from?

| Choice | What it does | What you supply |
| --- | --- | --- |
| **Download series** | Downloads every episode of the selected catalogue title and merges them into one MP4 | A title that has an authorized download source |
| **Import licensed list** | Downloads and merges every entry in a list from a publisher or distributor | The list as a file, text or HTTPS address |
| **Combine local files** | Merges numbered MP4s already on your PC. It never downloads | A folder of numbered files |

**Hongguo titles cannot currently be downloaded.** No authorized Hongguo download feed was found in the 2J review. The catalogue count, such as 437 episodes, is information about the series and not a set of files. Open a title and select **Download series** to see the catalogue total, the number of episodes the website streams to guests and the number of authorized downloads. While that last number is 0 the download button stays disabled and nothing is queued. DramaDesk does not unlock episodes, sign requests as the Hongguo app or decrypt protected playback. Watch the series on Hongguo, combine files you already hold, or add a licensed list for that exact series. A list must match the series ID and the complete episode count. Once it matches, one button downloads, checks and merges every episode.

**Local folders are checked as you type.** The panel shows how many selected files were found and names any missing episodes, for example 5, 9–10. **Select only the N found** makes an explicit partial film. A missing or empty folder, unnumbered files, two files with the same episode number and numbers beyond the total each have their own message. Problems with your input stay on screen until you change it. Queue problems appear separately under Export queue.

Regression check for this workflow: set CHROMIUM and run python workflow_check.py with a test build that prints its address. It reads live public Hongguo metadata and uses a manifest fixture with unreachable hosts. It is not a Hongguo download test.

## Phase 2K · Automatic series lookup

Open **Connect a distributor** in Make one film. Save a trusted folder or a public HTTPS directory that supplies licensed lists in the strict Phase 2I JSON format. The directory is saved separately in provider.dat in the Windows profile using DPAPI. Disconnect removes that setting. No distributor is preconfigured. Use only directories you trust. Do not include credentials or a query string.

Choose **Download series** on a catalogue title. DramaDesk looks up one file named with the numeric Hongguo ID followed by .json. For a remote directory this sends the ID to the configured server. The title and total stay separate from the media. A matching SeriesID, exact count, unique episode IDs, ordered HTTPS links, license reference and SHA-256 values are required. Review rights and destination before pressing Download & merge. **Check source** retries lookup. The original manual import and local merge workflows remain available.

For a standalone series use **Open a series by ID**. Local folders offer filename suggestions. To exercise this with real public media, copy source/undersea.json into a separate folder as undersea-kingdom-1936.json, select that folder and load undersea-kingdom-1936. This is a separate archive title. It cannot supply episodes for another show.

A missing source keeps series export disabled. The guest player does not supply authorized MP4 lists for the Hongguo titles tested. No extraction, account impersonation, rights verification service or playback decryption is included.
