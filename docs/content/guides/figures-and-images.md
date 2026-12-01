---
title: "Saving figures and images"
description: "Keep the charts and images of a conversation as local files next to the Markdown."
weight: 10
---

A conversation can have three kinds of pictures:

- charts that an answer draws as SVG markup,
- images with a public URL, such as images in search results,
- images that the user uploaded.

By default, gpt2md puts each chart in the document as inline SVG and links the remote images where they are. The `--images` flag saves both kinds as files.

## Save the files

```bash
gpt2md md https://chatgpt.com/share/<id> -O notes/chat.md --images notes/images
```

After this command:

- `notes/images/` has one `figure-<hash>.svg` file for each chart.
- `notes/images/` has one file for each remote image, with an extension from the content type.
- `notes/chat.md` links them with paths relative to the file, such as `![Figure 1](images/figure-b0fb090a70c5.svg)`.

When you do not set `-O`, the links use the `--images` path as you wrote it.

## File names

A chart file gets its name from a hash of the SVG content. An image file gets its name from a hash of its URL. When you run the command again, the charts get the same names, and gpt2md does not download an image again if its file is there. You can convert a conversation again after it changes, and the directory keeps one copy of each picture.

## What a chart file has

gpt2md evaluates the widget markup of the answer and writes each `svg` element as a standalone file:

- It adds the SVG namespace, so a browser or an image viewer can open the file.
- It sets the width and height from the view box when the source uses a percentage width.
- It sets a default font, `system-ui, sans-serif`, when the source has none.
- It removes event handlers such as `onClick`.

Small decorative marks, such as icons and connector lines, are dropped. gpt2md treats an SVG as decorative when it has no text and one side of its view box is 24 units or less.

When a chart is part of an interactive widget, the file shows the initial state of the widget. A line after the widget says so.

## Uploaded images

The files of images that a user uploads are not public, so gpt2md cannot download them. The document has a placeholder line with the file id and the size:

```markdown
> Image: file_abc123 (800x600)
```

To keep the real picture, save it from the chat app and put a link in the document by hand.

## Errors

When gpt2md cannot write a chart file, it writes the SVG inline and prints `gpt2md: figure: ...` to standard error. When an image does not download, the link stays remote and gpt2md prints `gpt2md: image <url>: ...`. The command does not stop for these errors.

## In a Go program

The `--images` flag uses two library functions. `gpt2md.SaveFigures` returns a function for `RenderOptions.Figure`, and `gpt2md.LocalizeImages` downloads the images of a rendered document. See [using the library](/guides/using-the-library/).
