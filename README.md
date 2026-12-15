# Vulkan & OpenGL Hover Docs

This repo contains two projects.

- [**docs_generator**](docs_generator) is a small Go CLI that converts the official Vulkan and OpenGL documentation to Markdown.
- [**vscode_extension**](vscode_extension) shows that documentation when you hover over a symbol in C or C++.

### Example

![preview](https://github.com/ivirtex/vulkan-hover-docs/blob/master/vscode_extension/images/screenshot.png?raw=true)

## Motivation

If you have ever written something in Vulkan, you probably know how verbose and extensive this API is.
For me, going back and forth to the documentation was pretty annoying and time consuming, that's why I created this project to help others with learning and using Vulkan.

## Documentation credits

The bundled Markdown is adapted and abridged from the [Vulkan reference pages](https://docs.vulkan.org/refpages/latest/refpages/), © The Khronos Group Inc., under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The extension code uses the MIT license.

OpenGL declarations and values come from the [Khronos registry](https://github.com/KhronosGroup/OpenGL-Registry) under [Apache 2.0](https://github.com/ivirtex/vulkan-hover-docs/blob/master/vscode_extension/docs/opengl/Apache-2.0.txt). The abridged [OpenGL reference pages](https://github.com/KhronosGroup/OpenGL-Refpages) use the Open Publication License or SGI Free Software License B. See the [page credits and license notices](https://github.com/ivirtex/vulkan-hover-docs/blob/master/vscode_extension/docs/opengl/NOTICE.txt).
