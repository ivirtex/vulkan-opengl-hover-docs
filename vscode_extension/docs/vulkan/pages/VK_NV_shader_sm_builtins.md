[**VK_NV_shader_sm_builtins**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_shader_sm_builtins.html) — device extension

## Description

This extension provides the ability to determine device-specific properties on NVIDIA GPUs. It provides the number of streaming multiprocessors (SMs), the maximum number of warps (subgroups) that can run on an SM, and shader builtins to enable invocations to identify which SM and warp a shader invocation is executing on.

This extension enables support for the SPIR-V `ShaderSMBuiltinsNV` capability.

These properties and built-ins **should** typically only be used for debugging purposes.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderSMBuiltinsFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSMBuiltinsFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderSMBuiltinsPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSMBuiltinsPropertiesNV.html)

## New Enum Constants

- `VK_NV_SHADER_SM_BUILTINS_EXTENSION_NAME`
- `VK_NV_SHADER_SM_BUILTINS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SM\_BUILTINS\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SM\_BUILTINS\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New or Modified Built-In Variables

- [`WarpsPerSMNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-warpspersmnv)
- [`SMCountNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-smcountnv)
- [`WarpIDNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-warpidnv)
- [`SMIDNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-smidnv)

## New SPIR-V Capabilities

- [`ShaderSMBuiltinsNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ShaderSMBuiltinsNV)
