[**VK_EXT_display_surface_counter**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_surface_counter.html) — instance extension

## Description

This extension defines a vertical blanking period counter associated with display surfaces. It provides a mechanism to query support for such a counter from a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object.

## New Commands

- [vkGetPhysicalDeviceSurfaceCapabilities2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilities2EXT.html)

## New Structures

- [VkSurfaceCapabilities2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2EXT.html)

## New Enums

- [VkSurfaceCounterFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagBitsEXT.html)

## New Bitmasks

- [VkSurfaceCounterFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCounterFlagsEXT.html)

## New Enum Constants

- `VK_EXT_DISPLAY_SURFACE_COUNTER_EXTENSION_NAME`
- `VK_EXT_DISPLAY_SURFACE_COUNTER_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
