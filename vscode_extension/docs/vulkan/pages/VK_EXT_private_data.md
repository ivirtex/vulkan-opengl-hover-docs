[**VK_EXT_private_data**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html) — device extension

## Description

This extension is a device extension which enables attaching arbitrary payloads to Vulkan objects. It introduces the idea of private data slots as a means of storing a 64-bit unsigned integer of application-defined data. Private data slots can be created or destroyed any time an associated device is available. Private data slots can be reserved at device creation time, and limiting use to the amount reserved will allow the extension to exhibit better performance characteristics.

## New Object Types

- [VkPrivateDataSlotEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotEXT.html)

## New Commands

- [vkCreatePrivateDataSlotEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePrivateDataSlotEXT.html)
- [vkDestroyPrivateDataSlotEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyPrivateDataSlotEXT.html)
- [vkGetPrivateDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPrivateDataEXT.html)
- [vkSetPrivateDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetPrivateDataEXT.html)

## New Structures

- [VkPrivateDataSlotCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfoEXT.html)
- Extending [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkDevicePrivateDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevicePrivateDataCreateInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePrivateDataFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrivateDataFeaturesEXT.html)

## New Enums

- [VkPrivateDataSlotCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html)

## New Bitmasks

- [VkPrivateDataSlotCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagsEXT.html)

## New Enum Constants

- `VK_EXT_PRIVATE_DATA_EXTENSION_NAME`
- `VK_EXT_PRIVATE_DATA_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_PRIVATE\_DATA\_SLOT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_PRIVATE\_DATA\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRIVATE\_DATA\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PRIVATE\_DATA\_SLOT\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.

## Examples

- In progress
