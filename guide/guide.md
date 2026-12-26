# Making a banner

A banner is one picture with a few words beside it, at the top of a readme.
You bring the idea, the picture and the words. Firehouse adds the lettering,
the colours, and the closing picture at the end of the readme.

## The steps

1. Run `firehouse start` at the top of the repository. It writes
   `{{.FilePath}}`, which has a word on every key, and a
   small slayer set that draws as it stands. It never writes over a file.
2. Read the project until you can say in one sentence what it is for, or what
   it feels like to use. Then think of one picture of that sentence.
3. Change the set until it is that picture. `slayer list kinds` names the
   things slayer can already make.
4. Ask slayer whether the set will draw. This draws nothing, and it takes a
   `.yaml` and not a `.yaz`:

       slayer assess {{.ScenePath}} \
         --camera {{.Camera}} --renderer {{.Renderer}}

5. Write the name, the tagline and the tags.
6. Run `firehouse build`. Slayer draws the set with its `{{.Renderer}}`
   renderer, in game's gpu lane, and firehouse lays the words over it.
7. Open the banner at its full size, {{.Width}} by {{.Height}}, and write down
   everything that is wrong with it. Mend that and build again, until you have
   nothing to write. Only then show it to anybody.
8. Run `firehouse preview` to see the whole readme, light and dark.
9. Commit `.firehouse/`, the set, the two pictures and the readme.
   `firehouse check` passes when nothing is out of date.

## The file

This is `{{.FilePath}}` as `firehouse start` writes it, in a
repository named quokka that has a `docs/` folder. Without one, `doc/assets`
is used.

```yaml
{{.File}}```

`scene` is a file in the repository, and one of three kinds:

- a `.yaml`, which is a slayer set.
- a `.yaz`, which is a set packed with every file it reads. Use this if the
  set reads others, because firehouse cannot see a change in those.
- a `.png` that is already drawn. Slayer is not asked for anything.

The set needs a camera named `{{.Camera}}`, or whatever `camera` says. The
closing picture goes beside the banner, here at `{{.Closing}}`.
Firehouse writes it, so don't make one.

## The layout

Places are in pixels from the top left corner.

- The picture is {{.Width}} wide and {{.Height}} high. Say so in the set's `film`. Another
  size works if it has the same shape.
- The panel under the words is solid from the left edge to {{.Solid}}, which is {{.SolidPart}}%
  of the width. Nothing you draw there can be seen.
- The panel fades out from {{.Solid}} to {{.Gone}}, which is {{.GonePart}}%. What you draw
  there is half seen, so let only scenery run into it.
- From {{.Gone}} to {{.Width}} is all yours. The subject goes there, whole, with some
  room round it.
- The words begin {{.WordsLeft}} from the left. The title stands on {{.TitleLine}} from the top,
  the tagline on {{.TaglineLine}} and {{.TaglineNext}}, and the tags on {{.TagsLine}}.
- A thin wash of the house's purple, `{{.Wash}}` at {{.WashPart}}%, lies over everything.
  Your colours come out a little nearer to it.

A camera puts what it looks at in the middle, at {{.Middle}}, where the panel is still
fading. So aim it to the left of the subject, and the subject falls on the
right.

## What makes a good one

- **One idea.** A stranger should get it at a glance, from the picture and
  the name together. If you have to explain it, find another.
- **About what the project is for, or how it feels.** Not how it is built.
  People don't look at a banner to learn the parts.
- **Only this project's.** Put another project's name on it. If it still
  works, it says nothing about yours.
- **Wit is welcome.** A joke that is true of the project is the best idea
  there is. A picture and a line that need each other are better than two
  that say the same thing.
- **Real things, made properly.** Take them from slayer's own registry, by
  kind. If slayer hasn't got the thing, model it until it is that thing.
- **One subject, large.** It should fill most of the height on the right,
  and still be plain when the banner is as narrow as a phone.
- **Few words.** The tagline is one or two short lines, broken where a
  person would take a breath. It says what is true today.
- **Colours that live with purple.** The panel is a dark purple and the
  title is pink. A dusk sky sits well beside them, with one warm or bright
  thing for the eye to go to.

## What goes wrong

Look for each of these by name in the picture you have.

- **The postcard.** A pretty view with a name on it, which could belong to
  any project. Go back to the sentence in step 2 and draw that.
- **The diagram.** Boxes and lines for the parts of the project. Draw what
  somebody gets from it instead.
- **The stand-in.** A box or a ball where a thing should be. Use a kind from
  the registry, or model the thing.
- **The buried subject.** Some of it is under the words or in the fade. Aim
  the camera further to the left, or move the subject to the right.
- **The speck.** The subject is small, and the scenery is what you see. Move
  the camera closer, or make `wide` smaller.
- **The crowd.** Two or three ideas at once. Keep the best one and take the
  others out.
- **The clash.** A large bright ground or sky fights the panel, and the edge
  of the panel shows. Darken it, or bring it nearer to purple.
- **The brochure.** Praise, or a promise of what the project will do. Say
  what it does now, in plain words.
- **The long line.** The words run out over the picture, or break in the
  middle of a thought. Cut words first, then move the break.
- **The boat.** It is the one that `firehouse start` gave you. Yours goes
  there.

## If it won't draw

- `has no camera named {{.Camera}}`: name one under `cameras` in the set.
- `game: exit status 1`: the lines under it are slayer's own. Mend the set
  and run the command in step 4 until it says the set will draw, then build
  again.
- `there is no ... here`: the rest of that line says what to do.

## A set that draws

This is `{{.ScenePath}}` as `firehouse start` writes it. It has the
shape of a good banner, with the subject on the right and a dusk sky behind
it. The idea is what it lacks, and that is yours.

```yaml
{{.Scene}}```
