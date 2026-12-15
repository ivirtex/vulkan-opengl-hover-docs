[**VK_KHR_shader_draw_parameters**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_draw_parameters.html) — device extension

## Description

This extension adds support for the following SPIR-V extension in Vulkan:

- `SPV_KHR_shader_draw_parameters`

The extension provides access to three additional built-in shader variables in Vulkan:

- `BaseInstance`, containing the `firstInstance` parameter passed to drawing commands,
- `BaseVertex`, containing the `firstVertex` or `vertexOffset` parameter passed to drawing commands, and
- `DrawIndex`, containing the index of the draw call currently being processed from an indirect drawing call.

When using GLSL source-based shader languages, the following variables from `GL_ARB_shader_draw_parameters` can map to these SPIR-V built-in decorations:

- `in int gl_BaseInstanceARB;` → `BaseInstance`,
- `in int gl_BaseVertexARB;` → `BaseVertex`, and
- `in int gl_DrawIDARB;` → `DrawIndex`.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1. However, the [`shaderDrawParameters`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderDrawParameters) feature bit was added to distinguish whether it is actually available or not.

## New Enum Constants

- `VK_KHR_SHADER_DRAW_PARAMETERS_EXTENSION_NAME`
- `VK_KHR_SHADER_DRAW_PARAMETERS_SPEC_VERSION`

## New Built-In Variables

- [`BaseInstance`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-baseinstance)
- [`BaseVertex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-basevertex)
- [`DrawIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-drawindex)

## New SPIR-V Capabilities

- [`DrawParameters`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DrawParameters)
