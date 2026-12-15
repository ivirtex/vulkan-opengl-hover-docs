[**VK_ARM_cooperative_matrix_layouts**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_cooperative_matrix_layouts.html) — device extension

## Description

This extension allows the use of Arm-specific cooperative matrix memory layouts introduced by `SPV_ARM_cooperative_matrix_layouts`.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixLayoutsFeaturesARM.html)

## New Enum Constants

- `VK_ARM_COOPERATIVE_MATRIX_LAYOUTS_EXTENSION_NAME`
- `VK_ARM_COOPERATIVE_MATRIX_LAYOUTS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_COOPERATIVE\_MATRIX\_LAYOUTS\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [`CooperativeMatrixLayoutsARM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-CooperativeMatrixLayoutsARM)
