[**FragInvocationCountEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/FragInvocationCountEXT.html) — Number of fragment shader invocations for a fragment

## Description

`FragInvocationCountEXT`

Decorating a variable with the `FragInvocationCountEXT` built-in decoration will make that variable contain the maximum number of fragment shader invocations for the fragment, as determined by `minSampleShading`.

If [Sample Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading) is not enabled, `FragInvocationCountEXT` will be filled with a value of 1.

### Valid Usage

- The `FragInvocationCountEXT` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `FragInvocationCountEXT` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `FragInvocationCountEXT` **must** be declared as a scalar 32-bit integer value
