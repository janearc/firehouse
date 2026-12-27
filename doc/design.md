# The design

Each repository says what is its own in `.firehouse/firehouse.yaml`.
Firehouse knows the rest, draws what changed, and seals it. The pictures
are committed with the code and go out in a release.

## The file

    house: janearc
    name: nilgai
    tagline:
      - looking for little blue dots
      - in the hardest place to look.
    tags: [go, x-ray, gamma, infrared]
    scene: doc/assets/banner.yaml
    banner: doc/assets/banner.png

- `house` is whose style this is: `janearc`, `slayer-engine` or `the-vorrh`.
- `name` is the title, in the case it is written in.
- `tagline` is one or two lines, broken where they should break.
- `tags` are lower case here and capitals on the banner.
- `scene` is the slayer scene behind the words.
- `banner` is the picture firehouse writes.

Two more are for a banner made by hand:

- `camera` is the view of the scene to draw. It is `banner` when left out.
- `lettering` is an SVG to lay over the scene in place of the house's own.

A scene must have the camera it is drawn from. Firehouse reads the names of
its cameras and refuses one without it, before slayer is run. It can't tell for
a slayer job, whose set is in another file, and leaves that to slayer.

A scene may be a `.yaz`, which holds all it reads. That is the better kind:
a seal on a plain `.yaml` cannot see a change in a file the scene reads.

Paths start at the top of the repository. An unknown field is refused,
which pzm's `yamlfile.Read` already does.

## The house

A house holds what its repositories share: colours, faces, sizes, places
and the sign-off. Changing it makes every banner in it stale.

- Panel `#1b1236`, title `#f8cdfc`, tagline `#dcd6e6`, tags `#5fe3f7`.
- Title in Avenir, weight 800. Tagline in Avenir, weight 200.
- Tags in Menlo.
- A title with a descender, as the g in nilgai, sits 20 pixels higher.
- The sign-off is "small. practical. miracles." It is lettered on the closing
  picture, and is that picture's alt text.

## The verbs

- `firehouse start` writes `firehouse.yaml` and a small set that draws. It
  writes over nothing, and refuses a repository that has the first already.
- `firehouse guide` prints how to make a banner.
- `firehouse build` draws what changed, joins it, and writes the seals.
- `firehouse check` writes nothing, and fails if anything is stale.
- `firehouse preview` shows the readme at page width, light and dark, in a
  browser, before anything is committed. A native window can come later:
  lustre has the controls for one, and nothing yet that shows a page.

`game release` refuses a tree its checks have changed, so a release only
checks. A target named `test-firehouse` runs the check.

A file that is missing or wrong is refused in a line that says what to do next.

## The guide

An author, who is often an agent, may have nothing but the command. So the
command teaches: the steps, the layout, what makes a good banner, the faults by
name with their cures, and an example. It is `guide/guide.md`.

Its numbers are filled in from the constants the lettering is drawn with, and
a test measures the lettering and looks for each number in the guide. The
example in it is the pair of files `start` writes, from the same source.

The set it hands over is a fishing boat from slayer's registry. It holds the
place and shows the shape of a banner. The guide tells an author to replace it.

## The seals

`.firehouse/drawn.yaml` records what the banner was made from, by sha256.
The scene has its own hash, so a new tagline does not draw the scene again.
Another covers the words and the house. The last covers the finished
picture, so a banner edited by hand is stale too.

The slayer that drew a scene is recorded and does not make it stale. The
record ends in a seal line, in the format of game's `internal/seal`. It
is copied here for now.

## The closing picture

Every readme of a house ends on the same slim picture, 2000 by 400 pixels:

- `janearc`: San Francisco bay in fog, with both bridges, "small. practical.
  miracles." and "github/janearc"
- `slayer-engine`: the captain with his pipe, looking up at the stars, "a
  renderer for your universe." and "github/slayer-engine"
- `the-vorrh`: a lake in a forest, the moon going down behind the hills,
  "thinking. working. dreaming." and "github/the-vorrh"

It goes beside the banner, as `closing.png`. A repository says where its
banner is, so it is not asked twice, and one that keeps its pictures in
`docs/assets` does not grow a `doc/` folder. `start` uses `docs/assets` where
there is a `docs/` folder, and `doc/assets` where there is not.

The pictures are built into firehouse. A repository does not choose its
version. `build` writes the current one and `check` fails on any other, so a
release always goes out with the current picture, and an old release keeps the
one it had. Game carries nothing new.

## The icon

An account's icon is set by hand, on its settings page: github has no other
way to give it one. `icon/` keeps the ones made for a house, so that the one
in use can be found, and `preview` shows it on the page of an organization.

## The ends of the readme

Firehouse writes the top and the bottom of a readme, between markers. It
never touches the words between. The top is the banner. The bottom is the
closing picture and nothing else: what it has to say is lettered on it, so
no credit and no sign-off is written under it.

## Not built yet

- The three `.github` repositories, whose files GitHub shows for a whole
  account:
  the profile page, and a list of the family read from each `firehouse.yaml`.
- The seal, moved into puzzlemouth, so that others can use it.

Firehouse writes no workflows, and changes nothing on GitHub itself.
