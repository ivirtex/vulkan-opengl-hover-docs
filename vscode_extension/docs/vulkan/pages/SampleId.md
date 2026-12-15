[**SampleId**](https://docs.vulkan.org/refpages/latest/refpages/source/SampleId.html) — Sample ID within a fragment

## Description

`SampleId`

Decorating a variable with the `SampleId` built-in decoration will make that variable contain the [coverage index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) for the current fragment shader invocation. `SampleId` ranges from zero to the number of samples in the framebuffer minus one. If a fragment shader entry point’s interface includes an input variable decorated with `SampleId`, [Sample Shading](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-sampleshading) is considered enabled with a `minSampleShading` value of 1.0.

### Valid Usage

- The `SampleId` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `SampleId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SampleId` **must** be declared as a scalar 32-bit integer value
