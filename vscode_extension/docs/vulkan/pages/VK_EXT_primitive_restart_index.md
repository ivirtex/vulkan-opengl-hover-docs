[**VK_EXT_primitive_restart_index**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_primitive_restart_index.html) — device extension

## Description

This extension allows setting a custom primitive restart index. It is primarily intended to support GL emulation.

## New Commands

- [vkCmdSetPrimitiveRestartIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveRestartIndexEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePrimitiveRestartIndexFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrimitiveRestartIndexFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_PRIMITIVE_RESTART_INDEX_EXTENSION_NAME`
- `VK_EXT_PRIMITIVE_RESTART_INDEX_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRIMITIVE\_RESTART\_INDEX\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
