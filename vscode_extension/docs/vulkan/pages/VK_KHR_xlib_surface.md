[**VK_KHR_xlib_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_xlib_surface.html) — instance extension

## Description

The `VK_KHR_xlib_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to an X11 `Window`, using the Xlib client-side library, as well as a query to determine support for rendering via Xlib.

## New Commands

- [vkCreateXlibSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateXlibSurfaceKHR.html)
- [vkGetPhysicalDeviceXlibPresentationSupportKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceXlibPresentationSupportKHR.html)

## New Structures

- [VkXlibSurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkXlibSurfaceCreateInfoKHR.html)

## New Bitmasks

- [VkXlibSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkXlibSurfaceCreateFlagsKHR.html)

## New Enum Constants

- `VK_KHR_XLIB_SURFACE_EXTENSION_NAME`
- `VK_KHR_XLIB_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_XLIB\_SURFACE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
