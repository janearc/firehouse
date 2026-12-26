{{define "rules"}}
   What a set needs to know, so that it isn't learned from refusals:

   - The camera is named `{{.Camera}}`.
   - The words cover the left. The panel is solid to {{.SolidPart}}% of
     the width and gone at {{.GonePart}}%.
   - A camera puts what it looks at in the middle, so aim it to the left of
     the subject. The subject then falls on the right, whole, and fills most
     of the height.
   - Places are [east, north, up] in metres. A length or an angle is written
     {value: 3, unit: m}. A heading is from 0 to 360, never below.
   - Things, boxes, suns and materials are each a name with its keys under it,
     not a list with dashes.
   - Every material, box, sun and sky has `source`. `source: eye` is a value
     chosen by looking.
   - Colours are red, green and blue in linear light, from 0 to 1, so 0.2 is
     already bright. A sun may be above 1.
   - The house is purple and pink. A dusk sky and one warm light sit well by it.
{{end}}
