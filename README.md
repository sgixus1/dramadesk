# DramaDesk · Windows x64
Extract the entire ZIP to a writable folder. Keep all three executables together. Launch DramaDesk.exe with Microsoft Edge installed. It opens Edge in app mode using an ephemeral loopback-only Go process. Close the window to stop work. After 90 seconds without activity the idle process exits. Reopen the EXE if a suspended window loses its session. Executables are not signed by this project.

Browse the combined Hongguo collections or enter a film title and episode count manually. Search and genre filtering apply to loaded titles only. Choosing a poster opens details and links to the public player. Use for export fills the title and count. It does not supply media. Catalogue and artwork require network access and may be restricted by region. No Android login, offline cache extraction, playback decryption, automatic full-series retrieval, thumbnail generation or upload.

Use either a dedicated folder containing 001.mp4 through N.mp4 (the last number before the extension is used) or one direct HTTPS MP4 link per line in playback order. Use trusted files and URLs only. Every episode needs video and audio. Links are processed in order and the episode identity cannot be inferred from their content. The program doesn't detect different URLs containing identical footage. Downloads are temporary. Failed jobs need to be restarted. Keep enough free disk space for twice the expected output plus the largest input. Do not close the window while exporting.

Original mode (default) copies matching H.264 and AAC streams without re-encoding. For incompatible sources choose portrait or landscape. Both re-encode to 30 fps H.264 with black padding and stereo AAC. Optional SRT must be a single UTF-8 timeline covering the film. It becomes a selectable subtitle track. AMD AMF requires compatible drivers and FFmpeg support. On AMD encoder failure the full job restarts on CPU including any downloads. Default CPU encoding can take considerable time. Test a short export first. Keep your originals.

## Build and provenance
Original Go source and embedded HTML in source/. Go 1.24.4, standard library only. Linux tests require FFmpeg and ffprobe on PATH. Run go test -v. Build from source/ in Windows PowerShell with
    go build -trimpath -ldflags="-s -w -H windowsgui" -o ../DramaDesk.exe .
Public catalogue from https://hongguoduanju.com/ via embedded metadata. No third-party downloader source included.
FFmpeg and ffprobe from Gyan 9.1 essentials https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip
Original archive SHA256 b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd verified against publisher. See LICENSE for bundled FFmpeg GPL. Upstream sources https://ffmpeg.org/releases/ and build information https://www.gyan.dev/ffmpeg/builds/ . Do not redistribute without satisfying applicable source obligations.

## Phase 2B discovery
The homepage, three Hongguo category pages (real-drama, ai-drama, comic-drama) and rank/hot-drama supply a changing selection. Rank numbers apply only to matching titles. The feed indicator shows partial availability. Filters search loaded titles, metadata, actors, roles and series IDs. Separate terms with spaces. Search is limited to the current catalogue. Open a poster for details. A missing synopsis can trigger a public detail request. The site-reported accessible count refers to the public page and does not guarantee playback or file availability for any account or location. Use for export copies metadata only. Check that the source folder or links correspond to the chosen drama.
