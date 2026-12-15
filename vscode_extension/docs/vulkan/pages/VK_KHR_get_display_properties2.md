[**VK_KHR_get_display_properties2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_display_properties2.html) — instance extension

## Description

This extension provides new queries for device display properties and capabilities that can be easily extended by other extensions, without introducing any further queries. This extension can be considered the `VK_KHR_display` equivalent of the `VK_KHR_get_physical_device_properties2` extension.

## New Commands

- [vkGetDisplayModeProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayModeProperties2KHR.html)
- [vkGetDisplayPlaneCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayPlaneCapabilities2KHR.html)
- [vkGetPhysicalDeviceDisplayPlaneProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayPlaneProperties2KHR.html)
- [vkGetPhysicalDeviceDisplayProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayProperties2KHR.html)

## New Structures

- [VkDisplayModeProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeProperties2KHR.html)
- [VkDisplayPlaneCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneCapabilities2KHR.html)
- [VkDisplayPlaneInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneInfo2KHR.html)
- [VkDisplayPlaneProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneProperties2KHR.html)
- [VkDisplayProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayProperties2KHR.html)

## New Enum Constants

- `VK_KHR_GET_DISPLAY_PROPERTIES_2_EXTENSION_NAME`
- `VK_KHR_GET_DISPLAY_PROPERTIES_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_MODE\_PROPERTIES\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_PLANE\_CAPABILITIES\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_PLANE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_PLANE\_PROPERTIES\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_PROPERTIES\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
