# firehouse

<!-- firehouse: top -->
![firehouse: brand is onder controle](doc/assets/banner.png)
<!-- /firehouse: top -->

Firehouse makes the branding for a set of repositories, so that they look
like one family. All ur brand, onder mijn controle. Oké? Zeker, oké.

A repository says what is its own in `.firehouse/firehouse.yaml`:

    house: janearc
    name: nilgai
    tagline:
      - looking for little blue dots
      - in the hardest place to look.
    tags: [go, x-ray, gamma, infrared]
    scene: doc/assets/banner.yaz
    banner: doc/assets/banner.png

Firehouse adds the rest: the lettering and colours of the house, the banner
at the top of the readme, and the closing picture at the bottom. The words
between are yours, and it never changes them.

    firehouse start      write that file, and a small scene that draws
    firehouse guide      how to make a banner, and what a good one is
    firehouse prompt     what to tell a model, to have it make one quickly
    firehouse build      make what is out of date
    firehouse preview    look at it in a browser, light and dark
    firehouse check      fail if anything is out of date

## Using it

    go install github.com/janearc/firehouse/cmd/firehouse@latest

`build` needs a Mac, [slayer](https://github.com/slayer-engine/slayer) to
draw the scene, and [game](https://github.com/janearc/game), whose lane
keeps two drawings off the graphics card at once.

If the scene is a PNG, `build` needs neither slayer nor game. `preview` needs
a Mac. `check` needs only the repository.

Run `start`, read `guide`, and make the file and the scene your own. Then run
`build`, look with `preview`, and commit what it made. The guide is written for
an agent as much as for a person, and has all that either needs to begin.

Or have a model do it. `firehouse prompt` prints the whole job, to give to an
agent that can run slayer:

    firehouse prompt | claude

With `--for idea`, `--for scene` and `--for look` it prints a part of the job,
for a model that can only read and answer.

To have a release refuse old branding, give the repository a game target:

    test-firehouse . :: firehouse check

## What it won't do

It knows three houses, `janearc`, `slayer-engine` and `the-vorrh`, and they are
in its code. To use it for repositories of your own, fork it: a house is a few
lines in `brand/read.go` and a closing picture in `closing/`.

[The design](doc/design.md) says what is in the file, and how firehouse knows
that something is out of date.

<!-- firehouse: bottom -->
![small. practical. miracles.](doc/assets/closing.png)
<!-- /firehouse: bottom -->
