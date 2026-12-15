[**VK_NV_cooperative_vector**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html) — device extension

## Description

This extension adds support for using cooperative vector types in SPIR-V. Unlike cooperative matrix types, a variable with a cooperative vector type is logically stored in the invocation it belongs to, but they can cooperate behind the scenes when performing matrix-vector multiplies. Cooperative vectors do not require a fully occupied subgroup or uniform control flow like cooperative matrices, although these do increase the likelihood of being on the fast path. And unlike normal vector types, they have arbitrary length and support a relatively limited set of operations. These types are intended to help accelerate the evaluation of small neural networks, where each invocation is performing its own independent evaluation of the network.

Cooperative vector types are defined by the [`SPV_NV_cooperative_vector`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_cooperative_vector.html) SPIR-V extension and can be used with the [`GL_NV_cooperative_vector`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/nv/GLSL_NV_cooperative_vector.txt) GLSL extension.

This extension includes support for enumerating the combinations of types that are supported by the implementation, and for converting matrix data to and from an optimized opaque layout.

## New Commands

- [vkCmdConvertCooperativeVectorMatrixNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdConvertCooperativeVectorMatrixNV.html)
- [vkConvertCooperativeVectorMatrixNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixNV.html)
- [vkGetPhysicalDeviceCooperativeVectorPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesNV.html)

## New Structures

- [VkConvertCooperativeVectorMatrixInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoNV.html)
- [VkCooperativeVectorPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeVectorFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCooperativeVectorPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorPropertiesNV.html)

## New Unions

- [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html)
- [VkDeviceOrHostAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressKHR.html)

## New Enums

- [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html)
- [VkCooperativeVectorMatrixLayoutNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)

## New Enum Constants

- `VK_NV_COOPERATIVE_VECTOR_EXTENSION_NAME`
- `VK_NV_COOPERATIVE_VECTOR_SPEC_VERSION`
- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_FLOAT\_E4M3\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT\_E5M2\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT8\_PACKED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT8\_PACKED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- Extending [VkCooperativeVectorMatrixLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutEXT.html):

  - [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_COLUMN\_MAJOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)
  - [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_INFERENCING\_OPTIMAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)
  - [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_ROW\_MAJOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)
  - [VK\_COOPERATIVE\_VECTOR\_MATRIX\_LAYOUT\_TRAINING\_OPTIMAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutNV.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_CONVERT\_COOPERATIVE\_VECTOR\_MATRIX\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CONVERT\_COOPERATIVE\_VECTOR\_MATRIX\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COOPERATIVE\_VECTOR\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_VECTOR\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_VECTOR\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [CooperativeVectorNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeVectorNV)
