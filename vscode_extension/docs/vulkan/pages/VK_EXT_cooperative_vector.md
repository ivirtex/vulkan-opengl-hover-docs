[**VK_EXT_cooperative_vector**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html) — device extension

## Description

This extension adds support for per-invocation matrix-vector multiplication and outer-product accumulation using ordinary SPIR-V vector types. These operations are intended to accelerate the evaluation and training of small neural networks.

Unlike cooperative matrix operations, cooperative vector operations do not require a fully occupied subgroup or uniform control flow. Invocations **may** cooperate behind the scenes when performing matrix-vector multiplies, but the vectors and abstract matrix values are logically owned by individual invocations.

The matrix-vector and outer-product operations are each split into a pair of instructions. A matrix load produces an abstract matrix value that **can** be consumed by a matrix-vector multiply, and an outer product produces an abstract matrix accumulator that **can** be accumulated to memory.

This extension includes support for enumerating the combinations of types that are supported by the implementation, and for converting matrix data to and from an optimized opaque layout. It also optionally provides robust buffer access for cooperative vector matrix accesses.

This extension promotes the compatible API functionality of `VK_NV_cooperative_vector`.

## New Commands

- [vkCmdConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdConvertCooperativeVectorMatrixEXT.html)
- [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html)
- [vkGetPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html)

## New Structures

- [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html)
- [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeVectorFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorPropertiesEXT.html)

## New Unions

- [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html)
- [VkDeviceOrHostAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressKHR.html)

## New Enums

- [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html)
- [VkCooperativeVectorMatrixLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorMatrixLayoutEXT.html)

## New Enum Constants

- `VK_EXT_COOPERATIVE_VECTOR_EXTENSION_NAME`
- `VK_EXT_COOPERATIVE_VECTOR_SPEC_VERSION`
- Extending [VkComponentTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeKHR.html):

  - [VK\_COMPONENT\_TYPE\_FLOAT8\_E4M3\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_FLOAT8\_E5M2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_SINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
  - [VK\_COMPONENT\_TYPE\_UINT8\_PACKED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_CONVERT\_COOPERATIVE\_VECTOR\_MATRIX\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CONVERT\_COOPERATIVE\_VECTOR\_MATRIX\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COOPERATIVE\_VECTOR\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_VECTOR\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_VECTOR\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [CooperativeVectorEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeVectorEXT)
- [CooperativeVectorTrainingEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeVectorTrainingEXT)
