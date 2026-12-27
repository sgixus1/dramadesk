# Phase 2H provenance

The main baseline and archived history are recorded in HANDOFF.md. The GitHub phase-2g ZIP had SHA-256 6b70f7d4e58560e29d8ce26893d3eddf1d770d01af28032a7f4b82856e5c987b and embedded ce4a5fef8c75a843e9eff9290b7bae65511f5eae. The baseline differs from that archived tree only in workflow, ignore rules, history bundle and handoff. The 2H workflow records its own checkout SHA in COMMIT.txt. Existing FFmpeg provenance and QR dependency licenses are in README.md and vendor.

Public references reviewed

- https://github.com/aston314/hongguo-tv/tree/00ff1338a10d22a00a0db6c3f89724e78eb5bb89 including docs/lists-pagination.md, which lists download management as unimplemented.
- https://github.com/aston314/hongguo-tv-releases at 52b205cf787e281861528f4400b07db5cf62df26, release v0.2.206. Client distribution does not establish redistribution rights or an export API. No client code or secrets imported.
- https://hongguoduanju.com/player/7722558818290256921 and its public TVSeason links. Only the public preview was streamed.
- Republic Pictures, Undersea Kingdom (1936), https://archive.org/details/undersea-kingdom-1936 listed under https://creativecommons.org/licenses/by/4.0/ by the archive item. https://archive.org/metadata/undersea-kingdom-1936 supplied names, sizes, SHA-1 and alternate server dn710104.ca.archive.org. Local test derivatives included short excerpts, a hardware conversion and a chaptered stream copy. No media bundled.

Ordered source file names and archive SHA-1 values for this run

- 01 Beneath the Ocean Floor.mp4 99ec241d17217ad68b1d253925edb4751b08540c
- 02 The Undersea City.mp4 62d8ac845710868b81f23e5d1d5ce4ed75ddda90
- 03 Arena of Death.mp4 68dc1e9ec9f307ecf75ef84278a4ac09c8453802
- 04 Revenge of the Volkites.mp4 8ab388196e4bd2e260927a433113e5cde85e4b6a
- 05 Prisoners of Atlantis.mp4 39fc73d69f15505d69b6d6f0813bdbd64c4e49ab
- 06 The Juggernaut Strikes.mp4 1de86f2392a62e436cb5d59d1da6cda79a6ccc26
- 07 The Submarine Trap.mp4 806c5aafe28bbebd9fbd0f3077bc3adbf28eb9f9
- 08 Into the Metal Tower.mp4 06a823bb975ad0a89cdcf7071c43ce9deb8bbc2e
- 09 Death in the Air.mp4 2095470d377548cb066c6e1e8ade33d89f930eaa
- 10 Atlantis Destroyed.mp4 7041af17617835bad4877709e2682c6601d79e10
- 11 Flaming Death.mp4 6aaf5ffbf90e02ea7e7f9f3528f30334bb81dfcb
- 12 Ascent to the Upperworld.mp4 58b3a36a95bf2dd054adca6191dc70db3deeb3da

## Phase 2I

Parent 178c4b3267f51560d2dd7d1b3686756706a83e69. The built-in JSON example references the same Republic Pictures serial and CC BY 4.0 item listed above. Metadata and files came from https://archive.org/metadata/undersea-kingdom-1936 and the archive-listed alternate https://dn710104.ca.archive.org/0/items/undersea-kingdom-1936/ . SHA-256 values were computed locally after checking the original downloads against the archive SHA-1 list. The JSON uses the archive identifier and file names as IDs. Entries are presented in reverse order to exercise numerical ordering. No movies, clips or thumbnails are distributed.

Checked the official https://hongguoduanju.com/ catalogue and the three published episode pages for 7722558818290256921 again. Only one distinct embedded public video source was observed. No supported licensed Hongguo media manifest was available for positive full-series acceptance. Matching public metadata to a supplied list is a separate operation from obtaining the list or verifying rights.

## Phase 2J

Parent a37bbf5c583dc13e770bbfd17cb322811b92c1bd, tag phase-2i. Public Hongguo material was read without an account on 2026-12-27 and 2026-12-28 from Singapore. Results can differ by date and region.

- https://hongguoduanju.com/player/7722534784567626814 is the reported title, 魔神人生：弃子问天第六季. Its embedded metadata stated episode_cnt 437, accessible_episode_cnt 3, three entries in vid_list, protectedPlayback true and pay_type 0. The page rendered 30 episode buttons, 27 with a lock icon, starting at episode 4. One public video file was referenced, episode 1 at 360p, in a player marked nodownload. The page directs viewers to the Hongguo app for the full series.
- https://hongguoduanju.com/robots.txt disallows /player/*/*, /series/ and /query/. DramaDesk does not request those paths.
- No download feed, export API or distributor manifest was found on the site or through web searches. The viewer agreement for the Hongguo app could not be located, so its terms were not reviewed.
- https://github.com/aston314/hongguo-tv and https://github.com/aston314/hongguo-tv-releases were read as documentation only. Neither states a licence. They describe obtaining episodes with generated app request signatures, registered device identities and decryption of protected streams. That circumvents access controls. No code, keys, endpoints or method was used.

The Undersea Kingdom serial remains a separate licensed regression source, listed above. It is not evidence about Hongguo. The 437 clips used for the merge test were generated locally and are not distributed.

## Phase 2K · 2026-12-28

Parent a07a71017e62857e1c6eff4f2761deddac5cf903. Checked public player metadata through DramaDesk on Windows for https://hongguoduanju.com/player/7722534784567626814 (437) and https://hongguoduanju.com/player/7720137581140118552 (142). Both reported three guest episodes, three published pages, protected playback and a lock starting at episode 4. No authorized file feed was available for either. The source lookup uses an operator-configured folder or HTTPS directory and the existing strict JSON format. It does not contact a third-party provider by default. The separate end-to-end test uses the existing Undersea Kingdom source and license documented above.
