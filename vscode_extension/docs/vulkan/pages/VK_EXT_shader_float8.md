[**VK_EXT_shader_float8**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_float8.html) — device extension

## Description

This extension enables support for 8-bit floating-point data types as defined in SPV\_EXT\_float8.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderFloat8FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderFloat8FeaturesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_FLOAT8_EXTENSION_NAME`
- `VK_EXT_SHADER_FLOAT8_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_FLOAT8\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html) is supported:

- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_FLOAT8\_E4M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT8\_E5M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)

## New SPIR-V Capabilities

- [Float8EXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-Float8EXT)
- [Float8CooperativeMatrixEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-Float8CooperativeMatrixEXT)
