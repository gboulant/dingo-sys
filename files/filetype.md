# Determine the file type in pure go

Is it possible to implement the unix command named `file` in pure go.
The command `file` displays information concerning the internal structure of a
file (format, architecture, parameters like the pixels for an image,
etc.). For example:

```shell
$ file testfiles/document.pdf
document.pdf: PDF document, version 1.4
$ file testfiles/image.png
image.png: PNG image data, 2448 x 1634, 8-bit/color RGBA, non-interlaced
```

This demo example show how to pick the information from the header of a
file to determine (at least) the format of the file (png, pdf, docx,
...) and then choose the viewer relevant for this format.

The demo is inspired from the complete implementation in:

```shell
$ go get -u github.com/joeky888/fil
```

