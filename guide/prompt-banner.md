Make this repository's banner with firehouse and slayer. Work fast: spend your
time on the idea and on small looks, and draw it large once.

1. Run `firehouse start`. It writes {{.FilePath}} and a small slayer
   set that draws. Then read the readme, and no more than you need, and say in
   one sentence what the project is for or how it feels to use.
2. Think of three pictures of that sentence, one line each. Throw out any that
   would suit another project as well, and any that needs explaining. Keep one.
   It has one subject, and it is a real thing, not a diagram.
3. See if slayer makes the subject already: `slayer list kinds | grep -v '^ '`
   is every name. If it isn't there, build it from boxes, balls and tubes until
   it is that thing and not a stand-in for it.
4. Change the set that start wrote. Don't begin an empty one. Change the subject
   and the camera first, then the light, then the ground and sky.
{{template "rules" .}}
5. Ask whether it will draw. This draws nothing:

       slayer assess SET --camera {{.Camera}} \
         --renderer {{.Renderer}}

6. Take a quick look. It is small, and most sets take seconds:

       {{.Quick}}

   Open the picture. Write down what is wrong, worst first, mend the worst two
   things, and look again. Six quick looks are plenty. If one takes over a
   minute, the set has too much in it, so take something out.
7. Put the name, the tagline and the tags in {{.FilePath}}. Then run
   `firehouse build`, which draws it at {{.Width}} by {{.Height}} with the
   words on. Open that at full size. If something is wrong, go back to step 6
   to mend it.
8. Run `firehouse check`. Commit nothing until a person has seen the picture.

Finish with the path of the banner, the sentence it is a picture of, and what
you would still change. `firehouse guide` has more on every step.
