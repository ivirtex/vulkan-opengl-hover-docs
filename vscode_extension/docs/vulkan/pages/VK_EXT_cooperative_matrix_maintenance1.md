[**VK_EXT_cooperative_matrix_maintenance1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_matrix_maintenance1.html) — device extension

## Description

This extension adds several new features building on the cooperative matrix types added in VK\_KHR\_cooperative\_matrix. The goal is to add and accelerate features beyond just simple GEMM kernels, including adding support for type/use conversions, reductions, per-element operations, and conversion of an element index to a matrix coordinate.

The new functionality is defined by the [`SPV_EXT_cooperative_matrix_maintenance1`](https://github.khronos.org/SPIRV-Registry/extensions/EXT/SPV_EXT_cooperative_matrix_maintenance1.html) SPIR-V extension and can be used with the [`GLSL_EXT_cooperative_matrix_maintenance1`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/ext/GLSL_EXT_cooperative_matrix_maintenance1.txt) GLSL extension.

This extension also provides a new command to query the properties of cooperative matrices, which can be easily extended by other extensions in the future. The new query also includes inputs for the desired subgroup size and (when used together with extensions that support workgroup scope cooperative matrices, such as VK\_NV\_cooperative\_matrix2) the number of invocations in the local workgroup, allowing implementations to expose properties that are optimal or compatible only with specific subgroup sizes or local workgroup sizes.

## New Commands

- [vkGetPhysicalDeviceCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixProperties2EXT.html)

## New Structures

- [VkCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixProperties2EXT.html)
- [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixMaintenance1FeaturesEXT.html)

## New Enums

- [VkCooperativeMatrixFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html)

## New Bitmasks

- [VkCooperativeMatrixFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagsEXT.html)

## New Enum Constants

- `VK_EXT_COOPERATIVE_MATRIX_MAINTENANCE_1_EXTENSION_NAME`
- `VK_EXT_COOPERATIVE_MATRIX_MAINTENANCE_1_SPEC_VERSION`
- Extending [VkCooperativeMatrixFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html):

  - [VK\_COOPERATIVE\_MATRIX\_SATURATING\_ACCUMULATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COOPERATIVE\_MATRIX\_PROPERTIES\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_INFO\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_MAINTENANCE\_1\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [CooperativeMatrixReductionsEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixReductionsEXT)
- [CooperativeMatrixConversionsEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixConversionsEXT)
- [CooperativeMatrixPerElementOperationsEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixPerElementOperationsEXT)
- [CooperativeMatrixGetCoordinateEXT](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixGetCoordinateEXT)
