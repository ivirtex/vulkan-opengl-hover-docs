[**VK_KHR_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) — instance extension

## Description

The `VK_KHR_surface` extension is an instance extension. It introduces [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) objects, which abstract native platform surface or window objects for use with Vulkan. It also provides a way to determine whether a queue family in a physical device supports presenting to particular surface.

Separate extensions for each platform provide the mechanisms for creating [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) objects, but once created they may be used in this and other platform-independent extensions, in particular the `VK_KHR_swapchain` extension.

## New Object Types

- [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html)

## New Commands

- [vkDestroySurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySurfaceKHR.html)
- [vkGetPhysicalDeviceSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceCapabilitiesKHR.html)
- [vkGetPhysicalDeviceSurfaceFormatsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceFormatsKHR.html)
- [vkGetPhysicalDeviceSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModesKHR.html)
- [vkGetPhysicalDeviceSurfaceSupportKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfaceSupportKHR.html)

## New Structures

- [VkSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesKHR.html)
- [VkSurfaceFormatKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormatKHR.html)

## New Enums

- [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
- [VkCompositeAlphaFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompositeAlphaFlagBitsKHR.html)
- [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html)
- [VkSurfaceTransformFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagBitsKHR.html)

## New Bitmasks

- [VkCompositeAlphaFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompositeAlphaFlagsKHR.html)
- [VkSurfaceTransformFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceTransformFlagsKHR.html)

## New Enum Constants

- `VK_KHR_SURFACE_EXTENSION_NAME`
- `VK_KHR_SURFACE_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_SURFACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_NATIVE\_WINDOW\_IN\_USE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
  - [VK\_ERROR\_SURFACE\_LOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)

## Examples

> The example code for the `VK_KHR_surface` and `VK_KHR_swapchain` extensions was removed from the appendix after revision 1.0.29. This WSI example code was ported to the cube demo that is shipped with the official Khronos SDK, and is being kept up-to-date in that location (see: [https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c](https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c)).
