[**VK_NV_private_data_base_handle**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_private_data_base_handle.html) — device extension

## Description

Layers commonly wrap Vulkan device-level object handles. When a tool or application needs the driver’s underlying handle (for example, to communicate directly with the driver outside the layer chain), it has no standard way to recover it from a wrapped handle.

This extension exposes a mechanism that NVIDIA already ships internally: creating a [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) with [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html) and then calling `vkGetPrivateData` with that slot causes the implementation to return its own base handle for the object rather than any previously set private data.

Because `vkGetPrivateData` is already forwarded through the layer dispatch chain with each layer substituting the real handle for its wrapper, no new dispatch entry points are required.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePrivateDataBaseHandleFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrivateDataBaseHandleFeaturesNV.html)

## New Enum Constants

- `VK_NV_PRIVATE_DATA_BASE_HANDLE_EXTENSION_NAME`
- `VK_NV_PRIVATE_DATA_BASE_HANDLE_SPEC_VERSION`
- Extending [VkPrivateDataSlotCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBits.html):

  - [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRIVATE\_DATA\_BASE\_HANDLE\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
