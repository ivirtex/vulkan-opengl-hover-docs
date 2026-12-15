[**VK_EXT_host_query_reset**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_query_reset.html) — device extension

## Description

This extension adds a new function to reset queries from the host.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the EXT suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkResetQueryPoolEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetQueryPoolEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceHostQueryResetFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostQueryResetFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_HOST_QUERY_RESET_EXTENSION_NAME`
- `VK_EXT_HOST_QUERY_RESET_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_QUERY\_RESET\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
