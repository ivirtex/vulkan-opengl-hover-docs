[**VK_KHR_shader_bfloat16**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_bfloat16.html) — device extension

## Description

This extension enables support for bfloat16 (“brain float”) operations in shaders as defined in `SPV_KHR_bfloat16`.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderBfloat16FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderBfloat16FeaturesKHR.html)

## New Enum Constants

- `VK_KHR_SHADER_BFLOAT16_EXTENSION_NAME`
- `VK_KHR_SHADER_BFLOAT16_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_BFLOAT16\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_cooperative\_matrix](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html) is supported:

- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_BFLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)

## New SPIR-V Capabilities

- [BFloat16TypeKHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-BFloat16TypeKHR)
- [BFloat16DotProductKHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-BFloat16DotProductKHR)
- [BFloat16CooperativeMatrixKHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-BFloat16CooperativeMatrixKHR)
