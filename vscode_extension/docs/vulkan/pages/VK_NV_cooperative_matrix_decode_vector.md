[**VK_NV_cooperative_matrix_decode_vector**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_matrix_decode_vector.html) — device extension

## Description

This extension adds a device feature for the SPIR-V `CooperativeMatrixDecodeVectorNV` capability and the [`SPV_NV_cooperative_matrix_decode_vector`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_cooperative_matrix_decode_vector.html) SPIR-V extension.

When enabled, shaders may use an optional **decode vector** operand with `OpCooperativeMatrixLoadTensorNV` (see that SPIR-V extension) to load multiple block-adjacent elements per decode callback invocation.

An implementation **must** also support [VkPhysicalDeviceCooperativeMatrix2FeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrix2FeaturesNV.html)::`cooperativeMatrixBlockLoads` when exposing this extension.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixDecodeVectorFeaturesNV.html)

## New Enum Constants

- `VK_NV_COOPERATIVE_MATRIX_DECODE_VECTOR_EXTENSION_NAME`
- `VK_NV_COOPERATIVE_MATRIX_DECODE_VECTOR_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_DECODE\_VECTOR\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [CooperativeMatrixDecodeVectorNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixDecodeVectorNV)
