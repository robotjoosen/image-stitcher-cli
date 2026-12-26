
# image-stitcher docs

These pages describe v2.x. What each release changed for a caller is in [contract.md](contract.md#versions).

## Context

image-stitcher lays photos out on equally sized JPEG tiles. People run it by hand, and programs run it as a subprocess. The first use of that is making one swipeable Instagram post. What a program may rely on is in [contract.md](contract.md).

## Domain

- **Tile**: one exported JPEG. All tiles of a run have the same size.
- **Strip**: the tiles of a run side by side, in order. Positions in a plan are pixels on the strip.
- **Row**: photos that run on from tile to tile in flow mode. With `--max-width 0` a run has exactly one row.
- **Flow**, **single**: the two modes, see `README.md`.
- **Ratio**: the shape of a tile, by name: `square`, `portrait`, `tall`, `landscape`, `story`.
- **Plan**: where each photo lands and how many tiles that takes. `--analyse` prints it without making the tiles.

## Decisions

1. 2026-12-25, accepted: Instagram's limits stay out of this tool. It reports a tile count; the caller decides whether that is too many. A `--max-tiles` option was considered and dropped, because the caller needs the count beforehand anyway.
2. 2026-12-25, accepted: `--analyse` takes photo sizes, not files. A caller can plan before it has the photos, and planning stays instant.
3. 2026-12-25, accepted: the shape of a tile is a named `--ratio`, on the request of the owner, and not a height in pixels. `--target-size` stays the width and `square` the default, so existing commands give the same layout and the release is a minor one.
4. 2026-12-25, accepted: flow keeps scaling a row up to fill whole tiles and cropping top and bottom, also when a short row loses a lot. Single mode is there for whole photos.
5. 2026-12-26, accepted: in flow a wide photo is on at most two tiles and any other photo on one, on the request of the owner. Photos still share tiles where that crops less. This costs some extra cropping and sometimes a tile, and the order of the photos can now change the number of tiles. A photo too wide for its tiles is shown whole, with more white above and below, because the plan has no crop at the sides.

## Standards

- `go vet ./...` and `go test ./...` pass, run in a container:
  `docker run --rm -v "$PWD":/src -w /src golang:1.27.5 sh -c 'go vet ./... && go test ./...'`

## Specs

- [Tiles in the shape of a post](specs/post-tiles/spec.md)
