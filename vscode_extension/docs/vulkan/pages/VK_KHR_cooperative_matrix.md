[**VK_KHR_cooperative_matrix**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_cooperative_matrix.html) — device extension

## Description

This extension adds support for using cooperative matrix types in SPIR-V. Cooperative matrix types are medium-sized matrices that are primarily supported in compute shaders, where the storage for the matrix is spread across all invocations in some scope (usually a subgroup) and those invocations cooperate to efficiently perform matrix multiplies.

Cooperative matrix types are defined by the [`SPV_KHR_cooperative_matrix`](https://github.khronos.org/SPIRV-Registry/extensions/KHR/SPV_KHR_cooperative_matrix.html) SPIR-V extension and can be used with the [`GLSL_KHR_cooperative_matrix`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/khr/GLSL_KHR_cooperative_matrix.txt) GLSL extension.

This extension includes support for enumerating the matrix types and dimensions that are supported by the implementation.

## New Commands

- [vkGetPhysicalDeviceCooperativeMatrixPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixPropertiesKHR.html)

## New Structures

- [VkCooperativeMatrixPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeMatrixFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixFeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCooperativeMatrixPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixPropertiesKHR.html)

## New Enums

- [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html)
- [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html)

## New Enum Constants

- `VK_KHR_COOPERATIVE_MATRIX_EXTENSION_NAME`
- `VK_KHR_COOPERATIVE_MATRIX_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COOPERATIVE\_MATRIX\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [CooperativeMatrixKHR](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixKHR)
