[**ResourceHeapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/ResourceHeapEXT.html) — Pointer to the resource heap

## Description

`ResourceHeapEXT`

Decorating a variable with the `ResourceHeapEXT` built-in decoration will back it with the contents of the resource heap bound by [vkCmdBindResourceHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindResourceHeapEXT.html).

### Valid Usage

- The variable decorated with `ResourceHeapEXT` **must** be declared using the `UniformConstant` `Storage` `Class`
