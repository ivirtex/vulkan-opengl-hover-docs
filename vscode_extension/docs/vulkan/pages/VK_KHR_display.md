[**VK_KHR_display**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html) — instance extension

## Description

This extension provides the API to enumerate displays and available modes on a given device.

## New Object Types

- [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html)
- [VkDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeKHR.html)

## New Commands

- [vkCreateDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDisplayModeKHR.html)
- [vkCreateDisplayPlaneSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDisplayPlaneSurfaceKHR.html)
- [vkGetDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayModePropertiesKHR.html)
- [vkGetDisplayPlaneCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayPlaneCapabilitiesKHR.html)
- [vkGetDisplayPlaneSupportedDisplaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayPlaneSupportedDisplaysKHR.html)
- [vkGetPhysicalDeviceDisplayPlanePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayPlanePropertiesKHR.html)
- [vkGetPhysicalDeviceDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayPropertiesKHR.html)

## New Structures

- [VkDisplayModeCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeCreateInfoKHR.html)
- [VkDisplayModeParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html)
- [VkDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModePropertiesKHR.html)
- [VkDisplayPlaneCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneCapabilitiesKHR.html)
- [VkDisplayPlanePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlanePropertiesKHR.html)
- [VkDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPropertiesKHR.html)
- [VkDisplaySurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateInfoKHR.html)

## New Enums

- [VkDisplayPlaneAlphaFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagBitsKHR.html)

## New Bitmasks

- [VkDisplayModeCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeCreateFlagsKHR.html)
- [VkDisplayPlaneAlphaFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneAlphaFlagsKHR.html)
- [VkDisplaySurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateFlagsKHR.html)
- [VkSurfaceTransformFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DISPLAY_EXTENSION_NAME`
- `VK_KHR_DISPLAY_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_DISPLAY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
  - [VK\_OBJECT\_TYPE\_DISPLAY\_MODE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_MODE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_SURFACE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

> The example code for the `VK_KHR_display` and `VK_KHR_display_swapchain` extensions was removed from the appendix after revision 1.0.43. The display enumeration example code was ported to the cube demo that is shipped with the official Khronos SDK, and is being kept up-to-date in that location (see: [https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c](https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c)).
