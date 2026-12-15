[**SamplerHeapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/SamplerHeapEXT.html) — Pointer to the sampler heap

## Description

`SamplerHeapEXT`

Decorating a variable with the `SamplerHeapEXT` built-in decoration will back it with the contents of the sampler heap bound by [vkCmdBindSamplerHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindSamplerHeapEXT.html).

### Valid Usage

- The variable decorated with `SamplerHeapEXT` **must** be declared using the `UniformConstant` `Storage` `Class`
