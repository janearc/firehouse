# changelog

## v0.0.1

the first release.

- `firehouse start` writes `.firehouse/firehouse.yaml`, with a word on every
  key, and a small scene that draws. it writes over nothing
- `firehouse guide` is how to make a banner, and what a good one is. it is
  written for an agent as much as for a person
- `firehouse prompt` is what to give a model so that it makes the banner with
  slayer, quickly: small looks first and one large draw. `--for idea`, `scene`
  or `look` is one part of that, for a model that has no shell
- `firehouse build` makes the banner and the closing picture, and puts them in
  the readme. what you wrote between them is never changed
- `firehouse preview` shows the readme in a browser, light and dark
- `firehouse check` fails when anything is out of date, for a release to ask
- there are two houses, `janearc` and `slayer-engine`, each with a closing
  picture of its own
