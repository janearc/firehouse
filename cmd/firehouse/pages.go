package main

// The page each verb shows under its flags.

import "github.com/janearc/puzzlemouth/verb"

const startPage verb.Page = `# start

Writes two files. .firehouse/firehouse.yaml says what is the repository's own,
with a word on every key. banner.yaml is a small slayer set that draws as it
stands, for you to make your own. It goes in docs/assets if there is a docs
folder, and in doc/assets if not.

A file that is there already is never written over. Read firehouse guide next.`

const guidePage verb.Page = `# guide

Prints how to make a banner, for a person or an agent: the steps in order, the
file and its keys, where the words lie on the picture, what makes a good
banner, what goes wrong and how to mend it, and a set that draws.`

const promptPage verb.Page = `# prompt

Prints a prompt to give to a model as it is. The one for banner is the whole
job, for an agent that can run programs, and it is made to be quick: small
looks first, and one large draw.

	firehouse prompt | claude

The others are for a model that can only read and answer. Add what each asks
for at its end.

- idea: from a readme, what the picture should be
- scene: from that, a slayer set that draws
- look: from a draft and its set, what to mend`

const buildPage verb.Page = `# build

Reads .firehouse/firehouse.yaml, which firehouse start writes. Draws the
banner if its scene or words changed, puts the current closing picture beside
it, and writes the two ends of the readme. The words between are left alone.

A scene is drawn by slayer's gpu-native renderer, in game's gpu lane. Commit
what it made.`

const checkPage verb.Page = `# check

Reads .firehouse/firehouse.yaml, says each thing that is out of date and fails
if there is one. It writes nothing and needs no slayer. A game target named
test-firehouse runs it before a release.`

const previewPage verb.Page = `# preview

Shows README.md as github will, light and dark, on a desk or a phone. It is
drawn here from what is on disk, and nothing is sent anywhere.

A folder named .github shows profile/README.md on an organisation's page. One
named for its owner shows README.md on a person's. Any other is a repository.`
