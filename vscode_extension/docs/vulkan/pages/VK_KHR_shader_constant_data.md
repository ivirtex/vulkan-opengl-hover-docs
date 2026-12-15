[**VK_KHR_shader_constant_data**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_constant_data.html) — device extension

## Description

This extension allows the use of the [`SPV_KHR_constant_data`](https://github.khronos.org/SPIRV-Registry/extensions/KHR/SPV_KHR_constant_data.html) extension in SPIR-V shader modules, which enables the specification and specialization of arrays of constant data.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderConstantDataFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderConstantDataFeaturesKHR.html)

## New Enum Constants

- `VK_KHR_SHADER_CONSTANT_DATA_EXTENSION_NAME`
- `VK_KHR_SHADER_CONSTANT_DATA_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_CONSTANT\_DATA\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [ConstantDataKHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ConstantDataKHR)
