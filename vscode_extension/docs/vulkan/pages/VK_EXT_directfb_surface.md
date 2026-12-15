[**VK_EXT_directfb_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_directfb_surface.html) — instance extension

## Description

The `VK_EXT_directfb_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to a DirectFB `IDirectFBSurface`, as well as a query to determine support for rendering via DirectFB.

## New Commands

- [vkCreateDirectFBSurfaceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDirectFBSurfaceEXT.html)
- [vkGetPhysicalDeviceDirectFBPresentationSupportEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDirectFBPresentationSupportEXT.html)

## New Structures

- [VkDirectFBSurfaceCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectFBSurfaceCreateInfoEXT.html)

## New Bitmasks

- [VkDirectFBSurfaceCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectFBSurfaceCreateFlagsEXT.html)

## New Enum Constants

- `VK_EXT_DIRECTFB_SURFACE_EXTENSION_NAME`
- `VK_EXT_DIRECTFB_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DIRECTFB\_SURFACE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
