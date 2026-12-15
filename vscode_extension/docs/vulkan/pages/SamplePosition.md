[**SamplePosition**](https://docs.vulkan.org/refpages/latest/refpages/source/SamplePosition.html) — Position of a shaded sample

## Description

`SamplePosition`

Decorating a variable with the `SamplePosition` built-in decoration will make that variable contain the sub-pixel position of the sample being shaded. The top left of the pixel is considered to be at coordinate (0,0) and the bottom right of the pixel is considered to be at coordinate (1,1).

If the render pass has a fragment density map attachment, the variable will instead contain the sub-fragment position of the sample being shaded. The top left of the fragment is considered to be at coordinate (0,0) and the bottom right of the fragment is considered to be at coordinate (1,1) for any fragment area.

If a fragment shader entry point’s interface includes an input variable decorated with `SamplePosition`, [Sample Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading) is considered enabled with a `minSampleShading` value of 1.0.

If the current pipeline uses [custom sample locations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-samplelocations) the value of any variable decorated with the `SamplePosition` built-in decoration is poison.

### Valid Usage

- The `SamplePosition` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `SamplePosition` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SamplePosition` **must** be declared as a two-component vector of 32-bit floating-point values
