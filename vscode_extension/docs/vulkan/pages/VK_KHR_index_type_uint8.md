[**VK_KHR_index_type_uint8**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_index_type_uint8.html) — device extension

## Description

This extension allows `uint8_t` indices to be used with [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html).

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceIndexTypeUint8FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIndexTypeUint8FeaturesKHR.html)

## New Enum Constants

- `VK_KHR_INDEX_TYPE_UINT8_EXTENSION_NAME`
- `VK_KHR_INDEX_TYPE_UINT8_SPEC_VERSION`
- Extending [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html):

  - [VK\_INDEX\_TYPE\_UINT8\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INDEX\_TYPE\_UINT8\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.
