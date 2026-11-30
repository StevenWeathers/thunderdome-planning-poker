# saferimg (src https://github.com/iamcalledrob/saferimg)

Checks an image's declared dimensions and the memory a decoded copy would need, without decoding it. Copied from
commit `2b50eb1c3d7c9ed8aac4968d507d3fc84c33b739` under its MIT license, see [LICENSE](LICENSE).

## Differences from the original

- The `disintegration/imaging` wrapper is left out.
- A size too large to fit in an `int` is reported as the largest `int` instead of overflowing.
- Palette images count one byte per pixel instead of the unknown model's 16.
- Images without pixels are refused.
- `PeekConfig` returns no reader on error.
- The tests build their images instead of using binary files.

## Limits

Only the header is read. It does not count the frames of an animation, nor confirm that the rest of the file decodes.
