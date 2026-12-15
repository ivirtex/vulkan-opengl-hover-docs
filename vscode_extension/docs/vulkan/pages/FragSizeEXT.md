[**FragSizeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/FragSizeEXT.html) — Size of the screen-space area covered by the fragment

## Description

`FragSizeEXT`

Decorating a variable with the `FragSizeEXT` built-in decoration will make that variable contain the dimensions in pixels of the [area](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-fragment-area) that the fragment covers for that invocation.

> When used in a custom resolve operation and the [`customResolve`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-customResolve) feature is enabled, the dimensions in pixels returned **may** be (1,1) if the fragment area was reduced.

If fragment density map is not enabled, `FragSizeEXT` will be filled with a value of (1,1).

### Valid Usage

- The `FragSizeEXT` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `FragSizeEXT` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `FragSizeEXT` **must** be declared as a two-component vector of 32-bit integer values
