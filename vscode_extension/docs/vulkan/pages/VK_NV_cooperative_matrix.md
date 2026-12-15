[**VK_NV_cooperative_matrix**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix.html) — device extension

## Description

This extension adds support for using cooperative matrix types in SPIR-V. Cooperative matrix types are medium-sized matrices that are primarily supported in compute shaders, where the storage for the matrix is spread across all invocations in some scope (usually a subgroup) and those invocations cooperate to efficiently perform matrix multiplies.

Cooperative matrix types are defined by the [`SPV_NV_cooperative_matrix`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_cooperative_matrix.html) SPIR-V extension and can be used with the [`GL_NV_cooperative_matrix`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/nv/GLSL_NV_cooperative_matrix.txt) GLSL extension.

This extension includes support for enumerating the matrix types and dimensions that are supported by the implementation.

## New Commands

- [vkGetPhysicalDeviceCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixPropertiesNV.html)

## New Structures

- [VkCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixPropertiesNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeMatrixFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCooperativeMatrixPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixPropertiesNV.html)

## New Enums

- [VkComponentTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- [VkScopeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html)

## New Enum Constants

- `VK_NV_COOPERATIVE_MATRIX_EXTENSION_NAME`
- `VK_NV_COOPERATIVE_MATRIX_SPEC_VERSION`
- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_FLOAT16\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT32\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT64\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT16\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT32\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT64\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT8\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT16\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT32\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT64\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT8\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- Extending [VkScopeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeKHR.html):

  - [VK\_SCOPE\_DEVICE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html)
  - [VK\_SCOPE\_QUEUE\_FAMILY\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html)
  - [VK\_SCOPE\_SUBGROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html)
  - [VK\_SCOPE\_WORKGROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COOPERATIVE\_MATRIX\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [`CooperativeMatrixNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixNV)
