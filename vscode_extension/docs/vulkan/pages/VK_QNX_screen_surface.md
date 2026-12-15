[**VK_QNX_screen_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QNX_screen_surface.html) — instance extension

## Description

The `VK_QNX_screen_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to a QNX Screen `window`, as well as a query to determine support for rendering to a QNX Screen compositor.

## New Commands

- [vkCreateScreenSurfaceQNX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateScreenSurfaceQNX.html)
- [vkGetPhysicalDeviceScreenPresentationSupportQNX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceScreenPresentationSupportQNX.html)

## New Structures

- [VkScreenSurfaceCreateInfoQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenSurfaceCreateInfoQNX.html)

## New Bitmasks

- [VkScreenSurfaceCreateFlagsQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenSurfaceCreateFlagsQNX.html)

## New Enum Constants

- `VK_QNX_SCREEN_SURFACE_EXTENSION_NAME`
- `VK_QNX_SCREEN_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SCREEN\_SURFACE\_CREATE\_INFO\_QNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
