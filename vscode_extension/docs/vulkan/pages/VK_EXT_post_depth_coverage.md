[**VK_EXT_post_depth_coverage**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_post_depth_coverage.html) — device extension

## Description

This extension adds support for the following SPIR-V extension in Vulkan:

- `SPV_KHR_post_depth_coverage`

which allows the fragment shader to control whether values in the `SampleMask` built-in input variable reflect the coverage after early [depth](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth) and [stencil](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-stencil) tests are applied.

This extension adds a new `PostDepthCoverage` execution mode under the `SampleMaskPostDepthCoverage` capability. When this mode is specified along with `EarlyFragmentTests`, the value of an input variable decorated with the [`SampleMask`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-samplemask) built-in reflects the coverage after the early fragment tests are applied. Otherwise, it reflects the coverage before the depth and stencil tests.

When using GLSL source-based shading languages, the `post_depth_coverage` layout qualifier from GL\_ARB\_post\_depth\_coverage or GL\_EXT\_post\_depth\_coverage maps to the `PostDepthCoverage` execution mode.

## New Enum Constants

- `VK_EXT_POST_DEPTH_COVERAGE_EXTENSION_NAME`
- `VK_EXT_POST_DEPTH_COVERAGE_SPEC_VERSION`

## New SPIR-V Capabilities

- [`SampleMaskPostDepthCoverage`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-SampleMaskPostDepthCoverage)
