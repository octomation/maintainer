# 2. Social preview image

`docs/public/thumb.png` shows the version at the bottom left. Patch only the
changed characters of the label, don't regenerate the image or resize or
requantize it: work on an untouched RGB copy at native resolution.
Coordinates are pixels from the top left as (x, y, width, height); the label
geometry is in `docs/README.md#social-preview-image`.

- The label uses a monospaced face close to Overpass Mono at 56 px,
  weight 450, `#4d7c0f`, with baseline y=1066. The editing box is
  (132, 1020, 195, 52). Cell boundaries are x=132, 165, 197, 230, 262,
  295, 327. Widths alternate between 33 and 32 px.
- Cover each changed cell with the matching part of the clean donor strip
  (358, 1020, 195, 52). For (x, 1020, w, 52), copy (358 + x - 132, 1020, w, 52).
  Keep unchanged cells intact.
- Copy a new glyph from the untouched label when it is there, with its
  antialiased fringe, shifted by whole cells (two cells are 65 px) at the same
  y, through a foreground mask that keeps the destination paper. Otherwise
  draw it at the baseline in the font above, rendered at 4× and downsampled
  as a patch, after matching an existing `0` or `1` on a scratch crop: the
  lettering was generated, the font name is an approximation.
- A longer version extends the editing box by whole cells into the blank
  space to the right; update the coordinates in this reference and in docs/README.md.

Compare the label at 4× and diff the images: only the editing box may change.
With Pillow, `before.png` being the untouched original:

```python
from PIL import Image, ImageChops
a = Image.open("before.png").convert("RGB")
b = Image.open("docs/public/thumb.png").convert("RGB")
assert a.size == b.size == (2400, 1260)
diff = ImageChops.difference(a, b)
bounds = diff.getbbox()
assert bounds is not None, "No version change"
x0, y0, x1, y1 = bounds
assert 132 <= x0 < x1 <= 327 and 1020 <= y0 < y1 <= 1072, bounds
outside = diff.copy()
outside.paste((0, 0, 0), (132, 1020, 327, 1072))
assert outside.getbbox() is None
for name, im in [("before", a), ("after", b)]:
    im.crop((116, 1006, 344, 1086)).resize((912, 320), Image.Resampling.NEAREST).save(name + "-label-4x.png")
print("Only the version label changed:", bounds)
```

Save `docs/public/thumb.png` as an RGB PNG with lossless compression.
The site and hubs share this file. Check that it is at most 2 MiB.

A prerelease doesn't change the image. Regenerate it in full only when the
wordmark, the slogan, the monospaced line or the brand colors change: with
Codex `gpt-6-astra` at `high` effort and image generation, from the prompt in
`docs/README.md#social-preview-image`. Then post-process it
to 2400×1260 RGB as described there, measure the label again, and update the
coordinates in both files and `width`, `height` and `alt` in
`docs/app/[[...mdxPath]]/page.jsx` if they changed.

## 3. Tag annotation

Follow the previous tag, `git tag -l --format='%(contents)' vX.Y.W`:

```text
vX.Y.Z — Slogan.

One or two sentences on what the release does, wrapped
at 72 columns.

- lowercase imperative bullets without trailing periods

Release notes: docs/content/changelog/vX.Y.Z.md
```

Same scope as the note. Write it to `.agents/release/vX.Y.Z/annotation.txt`:
`.agents/` is not tracked, so it never reaches a commit.
