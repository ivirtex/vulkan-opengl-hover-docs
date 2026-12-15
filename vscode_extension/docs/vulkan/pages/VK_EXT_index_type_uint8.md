[**VK_EXT_index_type_uint8**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_index_type_uint8.html) — device extension

## Description

This extension allows `uint8_t` indices to be used with [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html).

## Promotion to `VK_KHR_index_type_uint8`

All functionality in this extension is included in `VK_KHR_index_type_uint8`, with the suffix changed to KHR. The original enum names are still available as aliases of the KHR functionality.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceIndexTypeUint8FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIndexTypeUint8FeaturesEXT.html)

## New Enum Constants

- `VK_EXT_INDEX_TYPE_UINT8_EXTENSION_NAME`
- `VK_EXT_INDEX_TYPE_UINT8_SPEC_VERSION`
- Extending [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html):

  - [VK\_INDEX\_TYPE\_UINT8\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INDEX\_TYPE\_UINT8\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
