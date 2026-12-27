"""Compare ordered MP4 stream payloads for an Original mode export. Python 3.11+."""
import argparse
import hashlib
from pathlib import Path
import subprocess


def payload(ffmpeg, files, stream):
    digest = hashlib.sha256()
    for path in files:
        cmd = [ffmpeg, "-nostdin", "-v", "error", "-i", str(path),
               "-map", "0:" + stream + ":0", "-c", "copy"]
        if stream == "v":
            cmd += ["-bsf:v", "h264_mp4toannexb"]
        with subprocess.Popen(cmd + ["-f", "data", "pipe:1"], stdout=subprocess.PIPE) as proc:
            size = 0
            while chunk := proc.stdout.read(1024 * 1024):
                digest.update(chunk)
                size += len(chunk)
            if proc.wait() or not size:
                raise SystemExit(f"Cannot read {stream} from {path.name}")
    return digest.hexdigest()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("movie", type=Path)
    parser.add_argument("episodes", nargs="+", type=Path, help="MP4 files in playback order")
    args = parser.parse_args()
    for track in ("v", "a"):
        source = payload(args.ffmpeg, args.episodes, track)
        result = payload(args.ffmpeg, [args.movie], track)
        print(track, source, result, flush=True)
        if source != result:
            raise SystemExit("Payload mismatch. Check inputs, order and bitstream transformations.")
