[**ShadingRateKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/ShadingRateKHR.html) — Shading rate of a fragment

## Description

`ShadingRateKHR`

Decorating a variable with the `ShadingRateKHR` built-in decoration will make that variable contain the [fragment shading rate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate) for the current fragment invocation.

### Valid Usage

- The `ShadingRateKHR` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `ShadingRateKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ShadingRateKHR` **must** be declared as a scalar 32-bit integer value
