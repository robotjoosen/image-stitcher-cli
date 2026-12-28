---
type: Feature Spec
title: Tiles in the shape of a post
description: Tiles in the ratios of Instagram, planned before they are made, scaled once and within a fixed memory budget.
---

# Tiles in the shape of a post

Tiles in the shape of a post, planned before they are made. The options and the output are in the [contract](../../contract.md); the plan has a [schema](../../plan.schema.json).

Out of scope: a limit on the number of tiles, captions, archives, colour profiles, a preview image.

## Requirements

- TILE-001: `--ratio` sets the tile shape: `square` 1:1, `portrait` 4:5, `tall` 3:4, `landscape` 1.91:1, `story` 9:16; without it tiles are square, as in v1.0.1.
  Check: test `go test . -run '^TestRunRatio$'`
- TILE-002: `--max-width 0` puts all photos of a flow run in one row, however wide.
  Check: test `go test . -run '^TestRunOneRow$'`
- TILE-003: `--whitespace-v` is rejected when it is half of the tile height or more.
  Check: test `go test . -run '^TestRunRejectsPaddingWithoutRoom$'`
- TILE-004: An unknown ratio is rejected with exit code 1 and a message that lists the five names.
  Check: test `go test . -run '^TestRunRejectsUnknownRatio$'`
- TILE-005: A flow row is at most `--max-width` wide, counted with the white between its photos and at both ends, before it is filled up to whole tiles. A photo that is too wide by itself gets a row of its own.
  Check: test `go test ./internal/layout -run '^TestRowsCountsTheWhiteOfTheEdges$'`
- PLAN-001: `--analyse` prints the plan for the given sizes as JSON that `docs/plan.schema.json` accepts, and nothing else on stdout.
  Check: contract `go test . -run '^TestPlanMatchesSchema$'`
- PLAN-002: `--analyse` reads and writes no files and does not need `--input`.
  Check: test `go test . -run '^TestPlanTouchesNoFiles$'`
- PLAN-003: A size that is not two positive whole numbers joined by `x`, or an empty list, is rejected with exit code 1 and a message that names it.
  Check: test `go test . -run '^TestPlanRejectsBadSizes$'`
- PLAN-004: A plan for 40 photos is ready within 100 ms.
  Check: budget `go test . -run '^TestPlanIsFast$'`
- SCALE-001: In flow mode each photo is scaled once, from the original to its final size.
  Check: test `go test . -run '^TestFlowScalesOnce$'`
- SCALE-002: In flow mode a photo that is wider than high is on at most two tiles and any other photo on one, with the same white between all photos of a row.
  Check: property `go test . -run '^TestFlowPhotoSpan$'`
- SCALE-004: In flow mode a photo that is too wide for its tiles is whole, with more white above and below.
  Check: test `go test . -run '^TestFlowKeepsPanoramaWhole$'`
- SCALE-003: The program, started with `GOMEMLIMIT=350MiB`, uses at most 450 MB of memory at its peak for a full set of 6000x4000 photos on 1080x1350 tiles: 20 in single mode, and 10 in flow mode.
  Check: budget `go test . -run '^TestFullPostMemory$'`
- DIST-001: A release has a Linux arm64 archive with its `.sha256`, next to the four it has now.
  Check: sign-off: the owner sees `linux-arm64.tar.gz` on the release page
- PLAN-005: A run makes exactly the tiles its plan reports, with every photo at the planned place, for the same sizes and options.
  Check: property `go test . -run '^TestRunMatchesPlan$'`

## Scenarios

```gherkin
@TILE-001
Scenario Outline: Tiles in a named ratio
  Given a photo of 4000x6000
  When I run flow mode with --target-size 1080 --ratio <ratio>
  Then every tile is <size>
  Examples:
    | ratio     | size      |
    | square    | 1080x1080 |
    | portrait  | 1080x1350 |
    | tall      | 1080x1440 |
    | landscape | 1080x566  |
    | story     | 1080x1920 |

@TILE-004
Scenario: An unknown ratio
  When I run with --ratio panorama
  Then it exits with code 1 and names square, portrait, tall, landscape and story

@TILE-001
Scenario: Square without a height
  When I run with --target-size 1080 and no --ratio
  Then every tile is 1080x1080

@TILE-002
Scenario: One row for a long set
  Given 12 photos of 6000x4000
  When I run flow mode on 1080x1350 tiles with --max-width 0
  Then the photos run on in one row and there is no second row

@TILE-005
Scenario Outline: The white at both ends counts for the width of a row
  Given two photos of 1000x1310
  When I run flow mode on 1080x1350 tiles with 20 pixels of white and --max-width <limit>
  Then the photos are in <rows>
  Examples:
    | limit | rows     |
    | 2060  | one row  |
    | 2059  | two rows |

@TILE-003
Scenario: Padding that leaves no room
  When I run with --ratio portrait --whitespace-v 675
  Then it exits with code 1 and names --whitespace-v

@PLAN-001
Scenario: Plan one landscape photo in flow mode
  When I plan 6000x4000 in flow mode on 1080x1350 tiles
  Then the plan has 2 tiles and one photo at x 20, y 20, 2120 wide and 1310 high

@PLAN-002
Scenario: Plan without files
  When I plan without --input in an empty folder
  Then it exits with code 0 and the folder is still empty

@PLAN-003
Scenario Outline: A size that is no size
  When I plan "<sizes>"
  Then it exits with code 1 and the message names the wrong size
  Examples:
    | sizes         |
    | 6000          |
    | 0x4000        |
    | 6000x4000,axb |
    |               |

@SCALE-001
Scenario: Fine detail survives a short row
  Given a finely detailed photo of 2400x3600 that flow mode enlarges to fill its tile
  When I run flow mode
  Then the tile has the detail of one scale from the original

@SCALE-002
Scenario: A wide and a tall photo
  When I plan 6000x4000,4000x6000 in flow mode on 1080x1350 tiles
  Then the first photo is on tiles 1 and 2 and the second photo is on tile 3

@SCALE-004
Scenario: A panorama
  When I plan 6500x2400 in flow mode on 1080x1350 tiles
  Then the plan has 2 tiles and one photo at x 20, y 284, 2120 wide and 782 high, with nothing cropped
```

